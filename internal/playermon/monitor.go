package playermon

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"sync/atomic"
	"time"

	gorilla "github.com/gorilla/websocket"
	"github.com/sourcegraph/jsonrpc2"
	"github.com/sourcegraph/jsonrpc2/websocket"
)

type Config struct {
	PlayerCountCheckInterval      time.Duration `env:"PLAYERMON_PLAYER_COUNT_CHECK_INTERVAL"`
	MCServerManagementAPIEndpoint string        `env:"PLAYERMON_MC_MGMT_ENDPOINT,required"`
	MCServerManagementAPIToken    string        `env:"PLAYERMON_MC_MGMT_TOKEN,required"`
}

type ServerStopper interface {
	Stop() error
}

type Monitor struct {
	logger  *slog.Logger
	conf    Config
	stopper ServerStopper
}

func New(logger *slog.Logger, cfg Config, stopper ServerStopper) Monitor {
	return Monitor{
		logger:  logger,
		conf:    cfg,
		stopper: stopper,
	}
}

type player struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (m Monitor) Run(ctx context.Context) error {
	m.logger.InfoContext(ctx, "waiting for minecraft server management endpoint")
	if err := waitEndpointReady(m.conf.MCServerManagementAPIEndpoint, 20*time.Second); err != nil {
		return fmt.Errorf("wait endpoint ready: %w", err)
	}

	wsConn, resp, err := gorilla.DefaultDialer.Dial(m.conf.MCServerManagementAPIEndpoint, map[string][]string{
		"Authorization": {"Bearer " + m.conf.MCServerManagementAPIToken},
	})
	if err != nil {
		// connecting in general is broken, otherwise we have a response
		if resp == nil {
			return fmt.Errorf("dial: %w", err)
		}

		data, _ := io.ReadAll(resp.Body)
		m.logger.ErrorContext(
			ctx,
			"failed to connect to management api",
			"err", err,
			"status_code", resp.StatusCode,
			"body", string(data),
		)
		return fmt.Errorf("dial: %w", err)
	}

	m.logger.InfoContext(ctx, "started servermon")

	rpcConn := jsonrpc2.NewConn(ctx, websocket.NewObjectStream(wsConn), &m)
	defer rpcConn.Close()

	listTicker := time.NewTicker(1 * time.Second)
	defer listTicker.Stop()

	checkTicker := time.NewTicker(m.conf.PlayerCountCheckInterval)
	defer checkTicker.Stop()

	joined := atomic.Bool{}

	podName := os.Getenv("POD_NAME")
	if podName == "" {
		return fmt.Errorf("POD_NAME not set")
	}

	podNamespace := os.Getenv("POD_NAMESPACE")
	if podNamespace == "" {
		return fmt.Errorf("POD_NAMESPACE not set")
	}

	logger := m.logger.With("pod_name", podName, "pod_namespace", podNamespace)

	go func() {
		for range listTicker.C {
			players := make([]player, 0)

			if err := rpcConn.Call(ctx, "minecraft:players", nil, &players); err != nil {
				logger.ErrorContext(ctx, "failed to call players", "err", err)
				continue
			}

			logger.Debug("got players", "player_count", len(players))

			if len(players) > 0 {
				joined.Store(true)
			}
		}
	}()

	go func() {
		for range checkTicker.C {
			if joined.Load() {
				joined.Store(false)
				continue
			}

			logger.Info(
				"player count has been 0 for too long, deleting pod",
				"check_interval", m.conf.PlayerCountCheckInterval,
			)

			if err := m.stopper.Stop(); err != nil {
				logger.Error(
					"failed to stop server, retry happens next player count check",
					"err", err,
				)
			}
		}
	}()

	<-ctx.Done()
	return nil
}

// Handle is present, because jsonrpc2 crashes if we pass a nil handler to jsonrpc2.NewConn
// and receive a message afterward.
func (m Monitor) Handle(_ context.Context, _ *jsonrpc2.Conn, _ *jsonrpc2.Request) {}

func waitEndpointReady(endpoint string, timeout time.Duration) error {
	u, err := url.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("parse endpoint: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	for {
		conn, err := net.DialTimeout("tcp", u.Host, 1*time.Second)
		if err == nil {
			conn.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s did not respond within %v", u.Host, timeout)
		case <-time.After(2 * time.Second):
			continue
		}
	}
}
