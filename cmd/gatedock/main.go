// Command gatedock is the GateDock Gateway + embedded Console binary.
package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/gatedock/gatedock/internal/config"
	"github.com/gatedock/gatedock/internal/core"
	"github.com/gatedock/gatedock/internal/gateway"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/sqldb"
)

//go:embed all:console
var consoleEmbed embed.FS

func main() {
	cfg, err := config.ParseFlags(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	warnings, err := cfg.Validate()
	if err != nil {
		log.Fatal(err)
	}
	for _, w := range warnings {
		log.Printf("config warning: %s", w)
	}

	st, err := sqldb.Open(cfg.EffectiveDBURL())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer st.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// SIGHUP reopens GATEDOCK_AUDIT_FILE after logrotate rename (or use copytruncate).
	sighup := make(chan os.Signal, 1)
	signal.Notify(sighup, syscall.SIGHUP)
	defer signal.Stop(sighup)

	iamSvc := &iam.Service{Store: st}
	if cfg.Dev {
		if _, err := iamSvc.SeedAdmin(ctx, "admin", "admin"); err != nil {
			log.Fatalf("seed admin: %v", err)
		}
		log.Printf("dev mode: local admin user admin / admin")
	} else {
		u, pw, err := iamSvc.BootstrapFirstAdmin(ctx)
		if err != nil {
			log.Fatalf("bootstrap: %v", err)
		}
		if u != nil && pw != "" {
			log.Printf("first-run bootstrap admin created: username=%s password=%s (change immediately)", u.Username, pw)
		}
	}

	coreDevURL := ""
	if cfg.Dev {
		coreDevURL = core.DevAppsURLFromEnv()
		if coreDevURL != "" {
			log.Printf("dev mode: Core Docked Apps HMR entries from %s", coreDevURL)
		}
	} else if url := core.DevAppsURLFromEnv(); url != "" {
		log.Printf("ignoring %s=%s (Core Docked Apps HMR requires --dev)", core.CoreAppsDevURLEnv, url)
	}
	handlers, err := core.RegisterWithDevURL(ctx, st, coreDevURL)
	if err != nil {
		log.Fatalf("core apps: %v", err)
	}

	consoleFS, err := loadConsole(cfg.ConsoleDir)
	if err != nil {
		log.Fatalf("console: %v", err)
	}

	srv, err := gateway.New(cfg, st, consoleFS)
	if err != nil {
		log.Fatalf("gateway: %v", err)
	}
	srv.UIRuntime = core.UIRuntimeFS()
	srv.MountCoreHandlers(handlers)

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-sighup:
				log.Printf("SIGHUP: reopening audit file sink")
				srv.ReopenAuditFile()
			}
		}
	}()

	if err := srv.Start(ctx); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func loadConsole(override string) (fs.FS, error) {
	if override != "" {
		return os.DirFS(override), nil
	}
	sub, err := fs.Sub(consoleEmbed, "console")
	if err != nil {
		return nil, err
	}
	// Verify index exists; if embed is a placeholder, still return it.
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		log.Printf("warning: embedded console missing index.html (%v); serving placeholder", err)
	}
	return sub, nil
}

// Ensure strings import used if needed for future flags.
var _ = strings.Contains
