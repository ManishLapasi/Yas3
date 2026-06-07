package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"

	"yas/server"
	"yas/shared"
	"yas/types"
	"yas/utils"
	"yas/dbops"
)


func main() {
    slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
        AddSource: true,
        Level:     slog.LevelInfo,
    })))

	config, err := utils.ReadSection[types.Config]("config.ini", "general") 
	if err != nil {
		slog.Error("Error while loading config", "err", err)
		return
	}
	dbConfig, err := utils.ReadSection[types.DBConfig]("config.ini", "db")
	if err != nil {
		slog.Error("Error while loading dbConfig", "err", err)
		return
	}
	concurrencyConfig, err := utils.ReadSection[types.ConcurrencyConfig]("config.ini", "concurrency")
	if err != nil {
		slog.Error("Error while loading concurrencyConfig", "err", err)
		return
	}
	shared.StoreManager, err = utils.ReadSection[types.StoreManager]("config.ini", "store")
	if err != nil {
		slog.Error("Error while loading store config", "err", err)
		return
	}

	s := &server.Server{
		Config: config, 
		Metadata: types.Metadata{
			Name: "YAS (Yet Another Store)",
			Version: "0.1.0",
		}, ConcurrencyConfig: concurrencyConfig,
	}

	dsn := fmt.Sprintf("postgresql://%v:%v@%v:%v/%v?sslmode=verify-full",dbConfig.Username, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.Database)
	
	dbops.Db, err = sql.Open("postgres", dsn)
	if err != nil {
		slog.Error("failed to connect database", "err", err)
		return
	}

    dbops.Db.SetMaxOpenConns(dbConfig.MaxOpenConnections)
    dbops.Db.SetMaxIdleConns(dbConfig.MaxIdleConnections)
    dbops.Db.SetConnMaxLifetime(time.Duration(dbConfig.ConnectionLifetimeInMinutes) * time.Minute)

	slog.Info("List of stores: ", "stores", shared.StoreManager.Stores)
	slog.Info("Starting up: ", "YAS Server", s.Metadata)

	shared.BufPool = make(chan []byte, s.ConcurrencyConfig.MaxUploadConcurrency)
	for range s.ConcurrencyConfig.MaxUploadConcurrency {
		shared.BufPool <- make([]byte, s.Config.Chunksize << 20)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.BaseHandler)
	mux.HandleFunc("POST /fileInfo", s.FileInfoHandler)
	mux.HandleFunc("POST /upload", s.UploadHandler)
	mux.HandleFunc("POST /download", s.DownloadHandler)
	if err := http.ListenAndServe(fmt.Sprintf("%v:%v", s.Config.Host, s.Config.Port), mux); err != nil {
		slog.Error("Server error", "err", err)
	}
}
