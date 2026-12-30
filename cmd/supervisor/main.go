package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"github.com/caarlos0/env/v11"
	imagev1 "github.com/spacechunks/image/v1"
	"github.com/spacechunks/supervisor/internal/playermon"
	"github.com/spacechunks/supervisor/internal/process"
	"github.com/spacechunks/supervisor/internal/serverconfig"
)

type config struct {
	ServerExecutablePath string           `env:"SUPERVISOR_SERVER_EXECUTABLE_PATH" envDefault:"/opt/mc/server.jar"`
	ServerWorkDir        string           `env:"SUPERVISOR_SERVER_WORK_DIR" envDefault:"/opt/mc"`
	PlayerMonConfig      playermon.Config `envPrefix:"SUPERVISOR_PLAYERMON_"`
}

func main() {
	var (
		logger      = slog.New(slog.NewJSONHandler(os.Stdout, nil))
		ctx, cancel = context.WithCancel(context.Background())
	)

	cfg, err := env.ParseAs[config]()
	if err != nil {
		die(logger, "failed to parse config", err)
	}

	rt, err := os.OpenRoot(cfg.ServerWorkDir)
	if err != nil {
		die(logger, "failed to open server work dir", err)
	}

	defer rt.Close()

	data, err := os.ReadFile(filepath.Join(cfg.ServerWorkDir, "image-config.json"))
	if err != nil {
		die(logger, "failed to read image-config.json", err)
	}

	var imageCfg imagev1.Config
	if err := json.Unmarshal(data, &imageCfg); err != nil {
		die(logger, "failed parse image-config.json", err)
	}

	logger.Info(
		"found image config",
		"platform", imageCfg.Platform,
		"created_by", imageCfg.CreatedBy,
		"created", imageCfg.Created,
		"version", imageCfg.Version,
		"cmd", strings.Join(imageCfg.CMD, " "),
	)

	// sanitize configs BEFORE reading credentials. config sanitization
	// will configure credentials if they are not present.
	if err := serverconfig.SanitizeConfigs(rt); err != nil {
		die(logger, "failed to sanitize configs", err)
	}

	endpoint, secret, err := serverconfig.MCMgmtServerCredentials("paper", rt)
	if err != nil {
		die(logger, "failed to read mc mgmt server credentials", err)
	}

	cfg.PlayerMonConfig.MCServerManagementAPIEndpoint = endpoint
	cfg.PlayerMonConfig.MCServerManagementAPIToken = secret

	proc, err := process.Run(
		cfg.ServerWorkDir,
		imageCfg.CMD[0],
		imageCfg.CMD[1:]...,
	)
	if err != nil {
		die(logger, "failed to run minecraft server", err)
	}

	mon := playermon.New(
		logger.With("component", "playermon"),
		cfg.PlayerMonConfig,
		proc,
	)

	go func() {
		if err := mon.Run(ctx); err != nil {
			logger.Error("failed to run playermon", "err", "err")
		}
		cancel()
	}()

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
