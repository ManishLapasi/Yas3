package main

import (
	"database/sql"
	_ "embed"
	"fmt"

	_ "github.com/lib/pq"
)

//go:embed sql_scripts/init.sql
var schema string

func initDB(db *sql.DB) error {
    if err := db.Ping(); err != nil {
        return err
    }

    if _, err := db.Exec(schema); err != nil {
		fmt.Print("Rollback transaction")
        return err
    }

    return nil
}
