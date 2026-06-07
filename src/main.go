package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB
var bufPool chan []byte
var storeManager StoreManager

func main() {
	config, err := readSection[Config]("config.ini", "general") 
	if err != nil {
		fmt.Printf("Error while loading config %v\n", err)
		return
	}
	fmt.Println(config)
	
		dbConfig, err := readSection[DBConfig]("config.ini", "db")
	if err != nil {
		fmt.Printf("Error while loading dbConfig %v\n", err)
		return
	}

	dsn := fmt.Sprintf("postgresql://%v:%v@%v:%v/%v?sslmode=verify-full",dbConfig.Username, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.Database)
	
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		fmt.Printf("failed to connect database %v", err)
	}

    db.SetMaxOpenConns(dbConfig.MaxOpenConnections)
    db.SetMaxIdleConns(dbConfig.MaxIdleConnections)
    db.SetConnMaxLifetime(time.Duration(dbConfig.ConnectionLifetimeInMinutes) * time.Minute)

	concurrencyConfig, err := readSection[ConcurrencyConfig]("config.ini", "concurrency")
	if err != nil {
		fmt.Printf("Error while loading dbConfig %v\n", err)
		return
	}

	s := &Server{
		config: config, 
		metadata: Metadata{
			Name: "YAS (Yet Another Store)",
			Version: "0.1.0",
		}, concurrencyConfig: concurrencyConfig,
	}

	storeManager = StoreManager{
		stores: []string{"/tmp/vol1","/tmp/vol2"},
		counter: atomic.Int64{},
	}
	
	bufPool = make(chan []byte, s.concurrencyConfig.MaxUploadConcurrency)
	for range s.concurrencyConfig.MaxUploadConcurrency {
		bufPool <- make([]byte, s.config.Chunksize << 20)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.baseHandler)
	mux.HandleFunc("POST /fileInfo", s.fileInfoHandler)
	mux.HandleFunc("POST /upload", s.uploadHandler)
	mux.HandleFunc("POST /download", s.downloadHandler)
	if err := http.ListenAndServe(fmt.Sprintf("%v:%v", s.config.Host, s.config.Port), mux); err != nil {
		fmt.Printf("Server error %v\n", err)
	}
}
