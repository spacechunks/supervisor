package playermon

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"time"

	gorilla "github.com/gorilla/websocket"
	"github.com/sourcegraph/jsonrpc2"
	"github.com/sourcegraph/jsonrpc2/websocket"
)

const pollInterval = 1 * time.Second

type Config struct {
	// EmptyServerTimeout is how long the server may have zero players
	// connected before it gets stopped.
	EmptyServerTimeout time.Duration `env:"PLAYERMON_EMPTY_SERVER_TIMEOUT" envDefault:"30s"`

	// EndpointUnreachableTimeout is how long the management endpoint may be
	// unreachable, be it during startup or once connected, before the
	// server gets stopped.
	EndpointUnreachableTimeout time.Duration `env:"PLAYERMON_ENDPOINT_UNREACHABLE_TIMEOUT" envDefault:"1m"`

	MCServerManagementAPIEndpoint string
	MCServerManagementAPIToken    string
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
	if err := waitEndpointReady(m.conf.MCServerManagementAPIEndpoint, m.conf.EndpointUnreachableTimeout); err != nil {
		m.logger.ErrorContext(ctx, "management endpoint unreachable for too long, stopping server", "err", err)
		return m.stop(ctx)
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

	rpcConn := jsonrpc2.NewConn(ctx, websocket.NewObjectStream(wsConn), &m)
	defer rpcConn.Close()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	now := time.Now()
	lastPlayerSeen := now
	lastReachable := now

	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-ticker.C:
			players, err := m.listPlayers(ctx, rpcConn)
			if err != nil {
				m.logger.ErrorContext(ctx, "failed to call players", "err", err)
			} else {
				lastReachable = now
				if len(players) > 0 {
					lastPlayerSeen = now
				}
			}

			var reason string
			switch {
			case now.Sub(lastReachable) >= m.conf.EndpointUnreachableTimeout:
				reason = "management endpoint unreachable for too long"
			case now.Sub(lastPlayerSeen) >= m.conf.EmptyServerTimeout:
				reason = "server empty for too long"
			default:
				continue
			}

			m.logger.InfoContext(ctx, reason+", stopping server")
			if err := m.stop(ctx); err != nil {
				m.logger.ErrorContext(ctx, "failed to stop server, retrying next check", "err", err)
				continue
			}

			return nil
		}
	}
}

func (m Monitor) listPlayers(ctx context.Context, rpcConn *jsonrpc2.Conn) ([]player, error) {
	players := make([]player, 0)
	if err := rpcConn.Call(ctx, "minecraft:players", nil, &players); err != nil {
		return nil, err
	}

	m.logger.Debug("got players", "player_count", len(players))
	return players, nil
}

func (m Monitor) stop(ctx context.Context) error {
	if err := m.stopper.Stop(); err != nil {
		return fmt.Errorf("stop: %w", err)
	}
	m.logger.InfoContext(ctx, "server stopped")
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
