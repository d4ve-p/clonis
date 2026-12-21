package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/d4ve-p/clonis/internal/auth"
	"github.com/d4ve-p/clonis/internal/backup"
	"github.com/d4ve-p/clonis/internal/database"
	"github.com/d4ve-p/clonis/internal/gdrive"
	"github.com/d4ve-p/clonis/internal/scheduler"
	"github.com/d4ve-p/clonis/internal/ui"
	"github.com/joho/godotenv"
)

func main() {
	log.Println("Clonis Backup Manager Starting...")

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("Warning: failed to load .env file: %v", err)
	}

	// Cleanup temp files
	if err := backup.CleanUpTempFiles(); err != nil {
		log.Fatalf("Failed to clean up temp files: %v", err)
	}

	// DB setup
	dbStore, err := database.GetDatabase()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer func() {
		if err := dbStore.Db.Close(); err != nil {
			log.Printf("Warning: failed to close database: %v", err)
		}
	}()

	// Drive service
	driveService := gdrive.Get(dbStore)
	backupEngine := backup.New(dbStore, driveService)

	// Cron service
	cronService := scheduler.New(dbStore, backupEngine)
	cronService.Start()
	defer cronService.Stop()

	// UI setup
	uiHandler := ui.New(dbStore)

	// Drive handler wrapper
	driveHandlers := &ui.DriveHandler{
		UI:      uiHandler,
		Service: driveService,
	}

	// Backup handler wrapper
	backupHandler := &ui.BackupHandler{
		UI:     uiHandler,
		Engine: backupEngine,
	}

	// Settings handler
	settingsHandler := &ui.SettingsHandler{
		UI:        uiHandler,
		Scheduler: cronService,
	}

	// Routes setup
	mux := http.NewServeMux()

	// Auth setup
	authManager := auth.New()

	// Serve Static Files
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Auth Routes
	loginPageHandler := http.HandlerFunc(uiHandler.ShowLogin)

	mux.HandleFunc("GET /login", loginPageHandler)
	mux.HandleFunc("POST /login", authManager.LoginHandler)
	mux.HandleFunc("GET /logout", authManager.LogoutHandler)

	// Dashboard
	dashboardHandler := http.HandlerFunc(uiHandler.DashboardHandler)
	mux.Handle("/", authManager.Middleware(dashboardHandler))
	// Dashboard - Browser
	browserHandler := http.HandlerFunc(uiHandler.BrowseHandler)
	mux.Handle("/browse", authManager.Middleware(browserHandler))

	// Settings Route
	settingsHandlerWrapper := http.HandlerFunc(settingsHandler.Update)
	mux.Handle("/settings/update", authManager.Middleware(settingsHandlerWrapper))

	// Google Drive Routes
	connectHandler := http.HandlerFunc(driveHandlers.Connect)
	mux.Handle("/drive/connect", authManager.Middleware(connectHandler))
	mux.HandleFunc("/drive/callback", driveHandlers.Callback)
	disconnectHandler := http.HandlerFunc(driveHandlers.Disconnect)
	mux.Handle("/drive/disconnect", authManager.Middleware(disconnectHandler))

	// Backup Routes
	runBackupHandler := http.HandlerFunc(backupHandler.Run)
	mux.Handle("/backup/run", authManager.Middleware(runBackupHandler))

	// Path Management
	addPathHandler := http.HandlerFunc(uiHandler.AddPathHandler)
	deletePathHandler := http.HandlerFunc(uiHandler.DeletePathHandler)
	mux.Handle("/add-path", authManager.Middleware(addPathHandler))
	mux.Handle("/delete-path", authManager.Middleware(deletePathHandler))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Server running on :%s\n", port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("Server error: %v", err)
		}
	case <-ctx.Done():
		log.Println("Shutdown signal received, stopping server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Graceful shutdown failed: %v", err)
		}
	}
}
