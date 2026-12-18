package main

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/caarlos0/env/v11"
	"github.com/spacechunks/supervisor/internal/process"
)

type config struct {
	ServerExecutablePath string `env:"SUPERVISOR_SERVER_EXECUTABLE_PATH" envDefault:"/opt/mc/server.jar"`
	ServerWorkDir        string `env:"SUPERVISOR_SERVER_WORK_DIR" envDefault:"/opt/mc"`
}

func main() {
	var (
		//cfg         playermon.Config
		logger      = slog.New(slog.NewJSONHandler(os.Stdout, nil))
		ctx, cancel = context.WithCancel(context.Background())
	)

	cfg, err := env.ParseAs[config]()
	if err != nil {
		die(logger, "failed to parse config", err)
	}

	//mon := playermon.New(
	//	logger.With("component", "playermon"),
	//	cfg,
	//	nil, // TODO: server stopper
	//)

	proc, err := process.Run(
		cfg.ServerWorkDir,
		"java",
		"-jar", cfg.ServerExecutablePath,
	)
	if err != nil {
		die(logger, "failed to run minecraft server", err)
	}

	serverLogger := logger.With("component", "server")
	go readLines(serverLogger, "stdout", proc.Stdout)
	go readLines(serverLogger, "stderr", proc.Stderr)

	wg := sync.WaitGroup{}
	wg.Add(1)

	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		s := <-c
		logger.Info("received shutdown signal", "signal", s.String())

		if err := proc.Signal(s); err != nil {
			logger.Error("failed to forward shutdown signal", "signal", s.String(), "err", err)
		}

		cancel()
	}()

	go func() {
		if err := proc.Wait(); err != nil {
			logger.Warn("server exit", "err", err)
		}

		wg.Done()
		cancel()
	}()

	//if err := mon.Run(ctx); err != nil {
	//	if !errors.Is(err, context.Canceled) {
	//		logger.ErrorContext(ctx, "failed to run servermon", "err", err)
	//		os.Exit(1)
	//	}
	//}

	<-ctx.Done()

	// wait until the minecraft server has finished shutting down
	wg.Wait()
}

func die(logger *slog.Logger, msg string, err error) {
	logger.Error(msg, "err", err)
	os.Exit(1)
}

func readLines(logger *slog.Logger, name string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		logger.Info(scanner.Text(), "stream", name)
	}
	if err := scanner.Err(); err != nil {
		logger.Error("read error", "stream", name, "err", err)
	}
}
