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
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/gatedock/gatedock/internal/store"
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

	st, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer st.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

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

	if err := applyBranding(ctx, st, cfg); err != nil {
		log.Fatalf("branding: %v", err)
	}

	handlers, err := core.Register(ctx, st)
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
	for id, h := range handlers {
		srv.CoreHandlers[id] = h
	}

	if err := srv.Start(ctx); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func applyBranding(ctx context.Context, st store.Store, cfg config.Config) error {
	b, err := st.GetBranding(ctx)
	if err != nil {
		return err
	}
	changed := false
	if cfg.Branding.OrgTitle != "" {
		b.OrgTitle = cfg.Branding.OrgTitle
		changed = true
	}
	if cfg.Branding.LogoURL != "" {
		b.LogoURL = cfg.Branding.LogoURL
		changed = true
	}
	if header := cfg.Branding.EffectiveHeaderBG(); header != "" {
		b.HeaderColor = header
		changed = true
	}
	if cfg.Branding.AccentColor != "" {
		b.AccentColor = cfg.Branding.AccentColor
		changed = true
	}
	if cfg.Branding.CustomCSS != "" {
		b.CustomCSS = cfg.Branding.CustomCSS
		changed = true
	}
	if changed {
		return st.SetBranding(ctx, b)
	}
	return nil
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
