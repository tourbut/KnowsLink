// Relay serves the relay.v1 API, member and owner web pages, and install files.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the runtime image has no zoneinfo; schedule.commit validates IANA zones with LoadLocation

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
	"github.com/tourbut/KnowsLink/internal/config"
	"github.com/tourbut/KnowsLink/internal/relay"
	"github.com/tourbut/KnowsLink/web"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	databaseURL, err := config.DatabaseURL()
	if err != nil {
		return err
	}
	redisURL, err := config.RedisURL()
	if err != nil {
		return err
	}
	address, err := config.ListenAddress()
	if err != nil {
		return err
	}
	poolConfig, err := relay.PoolConfig(databaseURL)
	if err != nil {
		return errors.New("database configuration failed")
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return errors.New("database configuration failed")
	}
	defer pool.Close()
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = pool.Ping(pingCtx)
	cancel()
	if err != nil {
		return errors.New("database ping failed")
	}
	redisOptions, err := redis.ParseURL(redisURL)
	if err != nil {
		return errors.New("redis configuration failed")
	}
	redisOptions.DisableIdentity = true
	// A single self-hosted Redis sends no maintenance notices; skip the handshake probe.
	redisOptions.MaintNotificationsConfig = &maintnotifications.Config{Mode: maintnotifications.ModeDisabled}
	rdb := redis.NewClient(redisOptions)
	defer func() { _ = rdb.Close() }()
	pingCtx, cancel = context.WithTimeout(ctx, 5*time.Second)
	err = rdb.Ping(pingCtx).Err()
	cancel()
	if err != nil {
		return errors.New("redis ping failed")
	}
	mux := http.NewServeMux()
	// Ready means both stores answer: without Redis every relay transaction is unavailable.
	mux.Handle("/healthz", healthHandler(func(ctx context.Context) error {
		if err := pool.Ping(ctx); err != nil {
			return err
		}
		return rdb.Ping(ctx).Err()
	}))
	testAgents, err := relay.TestAgentAllowlist(os.Getenv("KNOWSLINK_TEST_AGENTS"))
	if err != nil {
		return err
	}
	service := &relay.Service{Pool: pool, Redis: rdb, Stopping: ctx, TestAgents: testAgents, SyntheticSignup: os.Getenv("KNOWSLINK_SYNTHETIC_SIGNUP") == "1", InstallDir: os.Getenv("KNOWSLINK_INSTALL_DIR")}
	if err := ownerStorage(service); err != nil {
		return err
	}
	googleCtx, googleCancel := context.WithTimeout(ctx, 6*time.Second)
	service.Google, err = relay.ConfigureGoogle(googleCtx, os.Getenv("KNOWSLINK_GOOGLE_CLIENT_ID"), os.Getenv("KNOWSLINK_GOOGLE_CLIENT_SECRET"), os.Getenv("KNOWSLINK_GOOGLE_REDIRECT_URL"))
	googleCancel()
	if err != nil {
		return err
	}
	if err := service.CheckSealKey(); err != nil {
		return err
	}
	if smtpURL := os.Getenv("KNOWSLINK_SMTP_URL"); smtpURL != "" {
		if service.Mail, err = relay.SMTPMailer(smtpURL, os.Getenv("KNOWSLINK_MAIL_FROM")); err != nil {
			return err
		}
	}
	// Trust the edge client-IP header only behind the Tunnel; otherwise rate keys use the socket address.
	switch header := os.Getenv("KNOWSLINK_CLIENT_IP_HEADER"); header {
	case "", "CF-Connecting-IP":
		service.ClientIPHeader = header
	default:
		return errors.New("KNOWSLINK_CLIENT_IP_HEADER must be empty or CF-Connecting-IP")
	}
	if service.WebUI, err = webUI(os.Getenv("KNOWSLINK_WEB_UI")); err != nil {
		return err
	}
	internal, err := internalServer(service, os.Getenv("KNOWSLINK_MCP_INTERNAL_SECRET"), os.Getenv("KNOWSLINK_MCP_INTERNAL_ADDR"))
	if err != nil {
		return err
	}
	go service.Cleanup(ctx)
	go func() {
		if moved, unreadable, err := service.Reseal(ctx); moved > 0 || unreadable > 0 || err != nil {
			log.Printf("reseal: moved=%d unreadable=%d finished=%t", moved, unreadable, err == nil)
		}
	}()
	go service.RemoteEvents(ctx)
	mux.Handle("/", service.Handler())
	servers := []*http.Server{listener(address, mux)}
	if internal != nil {
		servers = append(servers, internal)
	}
	result := make(chan error, len(servers))
	for _, server := range servers {
		go func() { result <- server.ListenAndServe() }()
	}
	log.Printf("relay starting; vendor effects and disclosure disabled; email login configured=%t; google login configured=%t; synthetic signup=%t; events webhook configured=%t; internal mcp listener=%t; web app=%t; memories=%t; files=%t", service.Mail != nil, service.Google != nil, service.SyntheticSignup, service.Sealer != nil, internal != nil, service.WebUI != nil, service.DataKeys != nil, service.DataKeys != nil && service.Files.Dir != "")
	select {
	case err := <-result:
		if !errors.Is(err, http.ErrServerClosed) {
			return errors.New("relay listener failed")
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, server := range servers {
			if err := server.Shutdown(shutdownCtx); err != nil {
				return errors.New("relay shutdown failed")
			}
		}
		return nil
	}
}

// ownerStorage sets the seal key, the owner storage keys and the limits. A malformed key stops startup. An absent seal key
// turns webhook Events subscriptions off, and absent owner keys stored memories; an unnumbered owner key or one that is
// also a seal key stops startup, because memories sealed under a wrong key would be lost with it.
func ownerStorage(service *relay.Service) (err error) {
	if service.Sealer, err = relay.NewSealer(os.Getenv("KNOWSLINK_SEAL_KEY")); err != nil {
		return fmt.Errorf("KNOWSLINK_SEAL_KEY: %w", err)
	}
	if service.DataKeys, err = relay.NewSealer(os.Getenv("KNOWSLINK_DATA_KEYS")); err != nil {
		return fmt.Errorf("KNOWSLINK_DATA_KEYS: %w", err)
	}
	if service.DataKeys != nil && (!service.DataKeys.Numbered() || service.DataKeys.SharesKey(service.Sealer)) {
		return errors.New("KNOWSLINK_DATA_KEYS must be numbered (<number>:<key>) and differ from KNOWSLINK_SEAL_KEY")
	}
	service.Memory = relay.DefaultMemoryLimits
	for name, limit := range map[string]*int64{"KNOWSLINK_MEMORY_ITEM_BYTES": &service.Memory.ItemBytes, "KNOWSLINK_MEMORY_OWNER_BYTES": &service.Memory.OwnerBytes, "KNOWSLINK_MEMORY_OWNER_ITEMS": &service.Memory.OwnerItems} {
		if *limit, err = config.Limit(name, *limit); err != nil {
			return err
		}
	}
	return fileSettings(service)
}

// fileSettings reads the file limits. Without a folder files are off; one that cannot be written stops startup instead
// of failing every file later.
func fileSettings(service *relay.Service) (err error) {
	f := relay.DefaultFileSettings
	most := int64(f.TTL / time.Second) // Redis keeps the records no longer
	seconds := most
	for name, limit := range map[string]*int64{"KNOWSLINK_FILE_BYTES": &f.ItemBytes, "KNOWSLINK_FILE_INLINE_BYTES": &f.InlineBytes, "KNOWSLINK_FILE_TTL_SECONDS": &seconds} {
		if *limit, err = config.Limit(name, *limit); err != nil {
			return err
		}
	}
	// A tool argument is held in memory, so it has a ceiling of its own.
	if f.InlineBytes > 1<<20 || seconds > most {
		return errors.New("KNOWSLINK_FILE_INLINE_BYTES must be at most 1048576 and KNOWSLINK_FILE_TTL_SECONDS at most 3600")
	}
	f.TTL = time.Duration(seconds) * time.Second
	switch keep := os.Getenv("KNOWSLINK_FILE_KEEP_ACKED"); keep {
	case "", "0":
	case "1":
		f.KeepAcked = true
	default:
		return errors.New("KNOWSLINK_FILE_KEEP_ACKED must be empty, 0 or 1")
	}
	if f.Dir = os.Getenv("KNOWSLINK_FILE_DIR"); f.Dir != "" {
		probe, err := os.CreateTemp(f.Dir, "probe-")
		if err != nil {
			return errors.New("KNOWSLINK_FILE_DIR must be a writable folder")
		}
		_, _ = probe.Close(), os.Remove(probe.Name())
	}
	service.Files = f
	return nil
}

func listener(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr: address, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
}

// webUI reads KNOWSLINK_WEB_UI: "1" serves the embedded web app on the page paths, "" or "0" keeps the
// server-rendered pages (the default and the rollback). An app switched on in a binary without one stops startup.
func webUI(v string) (fs.FS, error) {
	switch v {
	case "", "0":
		return nil, nil
	case "1":
		return web.Dist()
	}
	return nil, errors.New("KNOWSLINK_WEB_UI must be empty, 0 or 1")
}

// internalServer is the /internal/mcp listener for the Rust /mcp shell (SAR-MCP-RUST-001). Without a secret it is off, so
// an older compose file keeps a single public listener; the secret only proves the caller, never a principal.
func internalServer(service *relay.Service, secret, address string) (*http.Server, error) {
	if secret == "" {
		return nil, nil
	}
	if len(secret) < 32 {
		return nil, errors.New("KNOWSLINK_MCP_INTERNAL_SECRET must be at least 32 characters")
	}
	if address == "" {
		address = ":8081"
	}
	if _, port, err := net.SplitHostPort(address); err != nil || port == "" {
		return nil, errors.New("KNOWSLINK_MCP_INTERNAL_ADDR must contain a port")
	}
	return listener(address, service.InternalHandler(secret)), nil
}

func healthHandler(ping func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}
