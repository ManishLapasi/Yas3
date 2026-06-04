package main

import (
	"fmt"
	"database/sql"
	"log"
	_ "github.com/lib/pq"
	"time"
)

func main() {
	config, err := readSection[DBConfig]("config.ini", "db") 
	if err != nil {
		fmt.Printf("Error while loading config %v\n", err)
		return
	}
	
	s := &Server{dbconfig: config, metadata: Metadata{
		Name: "YAS-DB (Yet Another Store - DB)",
		Version: "0.1.0",
	}}

	dsn := fmt.Sprintf("postgresql://%v:%v@%v:%v/%v?sslmode=verify-full",s.dbconfig.Username, s.dbconfig.Password, s.dbconfig.Host, s.dbconfig.Port, s.dbconfig.Database)
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("failed to connect database", err)
	}

    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(25)
    db.SetConnMaxLifetime(5 * time.Minute)
	err = initDB(db)
	if err != nil {
		log.Fatal("Error while initializing db", err)
	}
	db.Close()
}
