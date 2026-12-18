package playermon_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	gorilla "github.com/gorilla/websocket"
	"github.com/sourcegraph/jsonrpc2"
	"github.com/spacechunks/supervisor/internal/mock"
	"github.com/spacechunks/supervisor/internal/playermon"
	"github.com/stretchr/testify/require"
)

type fakeManagementAPI struct {
	result    func() []player
	closeConn chan struct{}
}

type player struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (f fakeManagementAPI) serveWs(w http.ResponseWriter, r *http.Request) {
	upgrader := gorilla.Upgrader{}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	data, err := json.Marshal(f.result())
	if err != nil {
		log.Printf("marshal: %v\n", err)
		conn.Close()
		return
	}

	if f.closeConn != nil {
		go func() {
			<-f.closeConn
			conn.Close()
		}()
	}

	for {
		var req jsonrpc2.Request
		if err := conn.ReadJSON(&req); err != nil {
			log.Printf("read: %v\n", err)
			conn.Close()
			break
		}

		resp := jsonrpc2.Response{
			ID:     req.ID,
			Result: new(json.RawMessage(data)),
		}

		if err := conn.WriteJSON(resp); err != nil {
			log.Printf("write: %v\n", err)
			conn.Close()
			break
		}
	}
}

func (f fakeManagementAPI) Run(t *testing.T, port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		f.serveWs(w, r)
	})

	s := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: mux,
	}

	if err := s.ListenAndServe(); err != nil {
		require.NoError(t, err)
	}
}

func TestPlayerMonStopsServerWhenNoPlayers(t *testing.T) {
	var (
		ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
		fake        = fakeManagementAPI{
			result: func() []player {
				return []player{}
			},
		}
		stopper = mock.NewMockPlayermonServerStopper(t)
		mon     = playermon.New(
			slog.New(slog.NewTextHandler(os.Stdout, nil)),
			playermon.Config{
				EmptyServerTimeout:            1 * time.Second,
				EndpointUnreachableTimeout:    10 * time.Second,
				MCServerManagementAPIEndpoint: "ws://localhost:30749",
			},
			stopper,
		)
	)

	defer cancel()

	stopper.
		EXPECT().
		Stop().
		Return(nil)

	go fake.Run(t, 30749)
	go func() {
		err := mon.Run(ctx)
		require.NoError(t, err)
	}()

	<-ctx.Done()
}

func TestServerMonKeepsServerWhenPlayersArePresent(t *testing.T) {
	var (
		ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
		fake        = fakeManagementAPI{
			result: func() []player {
				return []player{
					{ID: "1", Name: "A"},
				}
			},
		}
		stopper = mock.NewMockPlayermonServerStopper(t)
		mon     = playermon.New(
			slog.New(slog.NewTextHandler(os.Stdout, nil)),
			playermon.Config{
				EmptyServerTimeout:            1 * time.Second,
				EndpointUnreachableTimeout:    10 * time.Second,
				MCServerManagementAPIEndpoint: "ws://localhost:30748",
			},
			stopper,
		)
	)

	defer cancel()

	go fake.Run(t, 30748)
	go func() {
		err := mon.Run(ctx)
		require.NoError(t, err)
	}()

	<-ctx.Done()

	stopper.AssertNotCalled(t, "Stop")
}

func TestServerMonStopsServerWhenEndpointUnreachable(t *testing.T) {
	var (
		ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
		closeConn   = make(chan struct{})
		fake        = fakeManagementAPI{
			result: func() []player {
				return []player{{ID: "1", Name: "A"}}
			},
			closeConn: closeConn,
		}
		stopper = mock.NewMockPlayermonServerStopper(t)
		mon     = playermon.New(
			slog.New(slog.NewTextHandler(os.Stdout, nil)),
			playermon.Config{
				EmptyServerTimeout:            10 * time.Second,
				EndpointUnreachableTimeout:    1 * time.Second,
				MCServerManagementAPIEndpoint: "ws://localhost:30751",
			},
			stopper,
		)
	)

	defer cancel()

	stopper.
		EXPECT().
		Stop().
		Return(nil)

	go fake.Run(t, 30751)

	go func() {
		err := mon.Run(ctx)
		require.NoError(t, err)
	}()

	// give the monitor time to connect and see players present, then cut
	// the connection so the management endpoint becomes unreachable.
	time.Sleep(500 * time.Millisecond)
	close(closeConn)

	<-ctx.Done()
}
