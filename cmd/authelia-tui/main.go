// Command authelia-tui runs the Bubble Tea v2 terminal UI for Authelia.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/pixelrazor/authelia-tui/internal/config"
	"github.com/pixelrazor/authelia-tui/internal/logging"
	"github.com/pixelrazor/authelia-tui/internal/theme"
	"github.com/pixelrazor/authelia-tui/internal/tui"
)

var version = "dev"

func resolveAutheliaConfigPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	info, err := os.Stat(raw)
	if err != nil || !info.IsDir() {
		return raw
	}
	for _, name := range []string{"configuration.yml", "configuration.yaml"} {
		candidate := filepath.Join(raw, name)
		if fi, statErr := os.Stat(candidate); statErr == nil && !fi.IsDir() {
			return candidate
		}
	}
	return raw
}

func resolveCLIPaths(tuiConfigFlag, autheliaConfigFlag, autheliaConfigAlias string) (tuiPath, autheliaPath string) {
	tuiPath = strings.TrimSpace(tuiConfigFlag)
	rawAuthelia := strings.TrimSpace(autheliaConfigFlag)
	if rawAuthelia == "" {
		rawAuthelia = strings.TrimSpace(autheliaConfigAlias)
	}
	autheliaPath = resolveAutheliaConfigPath(rawAuthelia)
	return tuiPath, autheliaPath
}

func main() {
	cliLog := logging.NewCLI(os.Stderr)

	var (
		flagTUIConfig    = flag.String("tui-config", "", "path to authelia-tui JSON config file")
		flagAutheliaCfg  = flag.String("config", "", "path to Authelia configuration.yml (or directory containing it)")
		flagConfigAlias  = flag.String("config-file", "", "alias for --config (path to Authelia configuration.yml)")
		flagDemo         = flag.Bool("demo", false, "launch in demo mode with a realistic sample dataset")
		flagURL          = flag.String("url", "", "Authelia portal URL (e.g. https://auth.example.com)")
		flagAdminURL     = flag.String("admin-url", "", "optional segregated Authelia admin listener URL")
		flagUsersFile    = flag.String("users-file", "", "path to Authelia users_database.yml")
		flagAutheliaBin  = flag.String("authelia-bin", "", "path to authelia CLI binary")
		flagUsername     = flag.String("username", "", "Authelia username")
		flagProfile      = flag.String("profile", "", "named profile from config.json")
		flagTheme        = flag.String("theme", "", "theme preset name or auto")
		flagTokenStorage = flag.String("token-storage", "", "session storage policy: keyring, file, or none")
		flagNoMouse      = flag.Bool("no-mouse", false, "disable mouse tracking")
		flagLogFile      = flag.String("log-file", "", "write structured TUI logs to this file")
		flagLogLevel     = flag.String("log-level", "", "log level (debug, info, warn, error)")
		flagVersion      = flag.Bool("version", false, "print version and exit")
	)
	flag.Parse()

	if *flagVersion {
		fmt.Printf("authelia-tui %s\n", version)
		return
	}

	cfgPath, autheliaCfgPath := resolveCLIPaths(*flagTUIConfig, *flagAutheliaCfg, *flagConfigAlias)
	if cfgPath == "" {
		var err error
		cfgPath, err = config.DefaultPath()
		if err != nil {
			cliLog.Error("failed to resolve config path", "err", err)
			os.Exit(1)
		}
	}
	cacheDir, err := config.DefaultCacheDir()
	if err != nil {
		cliLog.Warn("failed to resolve cache dir; opt-in file storage disabled", "err", err)
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		cliLog.Error("failed to load config", "path", cfgPath, "err", err)
		os.Exit(1)
	}
	if err := cfg.ApplyEnv(); err != nil {
		cliLog.Error("invalid environment override", "err", err)
		os.Exit(1)
	}

	// Apply explicit CLI flags on top of env overrides.
	if v := strings.TrimSpace(*flagProfile); v != "" {
		if err := cfg.SelectProfile(v); err != nil {
			cliLog.Error("invalid profile", "err", err)
			os.Exit(1)
		}
	}
	if v := strings.TrimSpace(*flagURL); v != "" {
		cfg.URL = v
	}
	if v := strings.TrimSpace(*flagAdminURL); v != "" {
		cfg.AdminURL = v
	}
	if autheliaCfgPath != "" {
		cfg.ConfigPath = autheliaCfgPath
	}
	if v := strings.TrimSpace(*flagUsersFile); v != "" {
		cfg.UsersFile = v
	}
	if v := strings.TrimSpace(*flagAutheliaBin); v != "" {
		cfg.AutheliaBin = v
	}
	if v := strings.TrimSpace(*flagUsername); v != "" {
		cfg.Username = v
	}
	if v := strings.TrimSpace(*flagTheme); v != "" {
		cfg.Theme = v
	}
	if v := strings.TrimSpace(*flagTokenStorage); v != "" {
		cfg.TokenStorage = strings.ToLower(v)
	}
	if *flagNoMouse {
		cfg.SetMouse(false)
	}

	logOpts := logging.FromEnv()
	if v := strings.TrimSpace(*flagLogFile); v != "" {
		logOpts.FilePath = v
	}
	if v := strings.TrimSpace(*flagLogLevel); v != "" {
		logOpts.Level = v
	}
	ring := logging.NewRingBuffer(500)
	logOpts.Ring = ring

	logger, closeLog, err := logging.NewTUI(logOpts)
	if err != nil {
		cliLog.Error("failed to initialize logger", "err", err)
		os.Exit(1)
	}
	defer func() { _ = closeLog() }()
	logger.Info("starting authelia-tui",
		"version", version,
		"demo", *flagDemo,
		"config_path", cfg.ConfigPath,
		"users_file", cfg.UsersFile,
		"url", cfg.URL,
		"admin_url", cfg.AdminURL,
		"theme", cfg.Theme,
		"mouse", cfg.MouseEnabled(),
		"log_level", logOpts.Level,
	)

	reg := theme.NewRegistry()
	if cfg.CustomThemePath != "" {
		custom, err := theme.LoadJSONFile(cfg.CustomThemePath)
		if err != nil {
			cliLog.Warn("failed to load custom theme; continuing with built-ins", "err", err)
		} else {
			reg.Register(custom)
		}
	}

	app := tui.New(tui.Options{
		Version:    version,
		Config:     cfg,
		ConfigPath: cfgPath,
		CacheDir:   cacheDir,
		Registry:   reg,
		Logger:     logger,
		LogRing:    ring,
		Demo:       *flagDemo,
	})

	prog := tea.NewProgram(app)
	if _, err := prog.Run(); err != nil {
		cliLog.Error("program exited with error", "err", err)
		os.Exit(1)
	}
}
