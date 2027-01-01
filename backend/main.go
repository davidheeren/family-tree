package main

import (
	"crypto/tls"
	"log"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/joho/godotenv"
)

type config struct {
	logger    *slog.Logger
	dataPath  string
	token     string
	people    []Person
	thumbPath string
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	port, ok := os.LookupEnv("PORT")
	if !ok {
		log.Fatal("PORT environment variable must be set")
	}

	dataPath, ok := os.LookupEnv("DATA_PATH")
	if !ok {
		log.Fatal("DATA_PATH environment variable must be set")
	}

	token, ok := os.LookupEnv("TOKEN")
	if !ok || token == "" {
		log.Fatal("TOKEN environment variable must be set")
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}))

	cfg := &config{
		logger:   logger,
		dataPath: dataPath,
		token:    token,
	}

	cfg.people, err = cfg.loadPeople()
	if err != nil {
		log.Fatal(err)
	}

	// MAIN_PERSON is who the tree shows first (people[0]).
	if id := os.Getenv("MAIN_PERSON"); id != "" {
		i := slices.IndexFunc(cfg.people, func(p Person) bool { return p.ID == id })
		if i == -1 {
			log.Fatalf("MAIN_PERSON %q has no people/%s.md", id, id)
		}
		cfg.people[0], cfg.people[i] = cfg.people[i], cfg.people[0]
	}

	cfg.thumbPath, err = thumbDir()
	if err != nil {
		log.Fatal(err)
	}
	cfg.generateThumbs()

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS13,
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      cfg.routes(),
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
		TLSConfig:    tlsConfig,
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	logger.Info("Serving server", slog.String("url", "http://localhost:"+port))
	err = srv.ListenAndServe()
	logger.Error(err.Error())
	os.Exit(1)
}
