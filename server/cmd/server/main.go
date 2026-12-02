package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strings"
	"time"

	"collectionmanager/internal/api"
	"collectionmanager/internal/evidence"
	"collectionmanager/internal/store"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/term"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func run() error {
	setupHospitals := len(os.Args) == 2 && os.Args[1] == "setup-hospitals"
	setup := len(os.Args) > 1 && !setupHospitals
	var password string
	if setup {
		if len(os.Args) != 4 || os.Args[1] != "setup-operator" {
			return fmt.Errorf("usage: setup-operator EMAIL \"DISPLAY NAME\" or setup-hospitals")
		}
		fmt.Fprint(os.Stderr, "Operator password (existing passwords are preserved): ")
		if term.IsTerminal(int(os.Stdin.Fd())) {
			value, err := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Fprintln(os.Stderr)
			if err != nil {
				return err
			}
			password = string(value)
		} else {
			scanner := bufio.NewScanner(os.Stdin)
			if !scanner.Scan() {
				return fmt.Errorf("expected a password on standard input")
			}
			password = scanner.Text()
		}
	}
	uri := env("MONGODB_URI", "mongodb://127.0.0.1:27017")
	if setupHospitals && uri != "mongodb://127.0.0.1:27017" && uri != "mongodb://localhost:27017" {
		return fmt.Errorf("setup-hospitals requires MongoDB on the local default port")
	}
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(5 * time.Second))
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	database := env("MONGODB_DATABASE", "collection_manager")
	if slices.Contains([]string{"admin", "local", "config"}, database) {
		return fmt.Errorf("choose a dedicated application database")
	}
	storage := store.New(client.Database(database))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := storage.Initialize(ctx); err != nil {
		return fmt.Errorf("initialize MongoDB database %q: %w", database, err)
	}
	if setupHospitals {
		demoCtx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		files, err := storage.SetupHospitals(demoCtx, "")
		if files.Backup != "" {
			fmt.Println("Sunrise backup:", files.Backup)
		}
		if files.Credentials != "" {
			fmt.Println("New demo logins:", files.Credentials)
		}
		if err != nil {
			return err
		}
		fmt.Println("Hospital demo ready in", database)
		return nil
	}
	if setup {
		codes, err := storage.SetupOperator(ctx, os.Args[2], os.Args[3], password)
		if err != nil {
			return err
		}
		fmt.Println("Operator ready. Sample machine QR payloads:", strings.Join(codes, ", "))
		return nil
	}
	addr := env("LISTEN_ADDR", "127.0.0.1:8080")
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	blobs, err := evidence.NewFromEnv(context.Background())
	if err != nil {
		return fmt.Errorf("evidence storage: %w", err)
	}
	server := &http.Server{Handler: api.New(storage, blobs), ReadHeaderTimeout: 5 * time.Second}
	stop, done := signal.NotifyContext(context.Background(), os.Interrupt)
	defer done()
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop.Done():
				return
			case <-ticker.C:
				cycle, cancel := context.WithTimeout(stop, 10*time.Second)
				err := storage.AutoClose(cycle)
				cancel()
				if err != nil && stop.Err() == nil {
					log.Printf("check missing stops: %v", err)
				}
			}
		}
	}()
	go func() {
		<-stop.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}()
	log.Printf("Collection manager listening on http://%s (database %s)", addr, database)
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
