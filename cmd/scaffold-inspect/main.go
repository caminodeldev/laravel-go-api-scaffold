package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/caminodeldev/laravel-go-api-scaffold/internal/schema"
	_ "github.com/jackc/pgx/v5/stdlib"
	"os"
	"time"
)

func main() {
	table := flag.String("table", "", "qualified table name, e.g. core.units")
	flag.Parse()
	if *table == "" {
		fmt.Fprintln(os.Stderr, "usage: scaffold-inspect --table core.units")
		os.Exit(2)
	}
	if _, _, err := schema.ParseTable(*table); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is required (do not put credentials in CLI arguments)")
		os.Exit(2)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var readOnly string
	if err = db.QueryRowContext(ctx, "SHOW transaction_read_only").Scan(&readOnly); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if readOnly != "on" {
		fmt.Fprintln(os.Stderr, "refusing connection: transaction_read_only is off; use a read-only database role or default_transaction_read_only=on")
		os.Exit(1)
	}
	result, err := schema.Inspect(ctx, db, *table)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err = enc.Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
