package schema

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"reflect"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// TestInspectorPostgresIntegration is opt-in: ordinary go test never touches PostgreSQL.
// The dedicated QA schema must be empty and only the dedicated laboratory account is used.
func TestInspectorPostgresIntegration(t *testing.T) {
	if os.Getenv("SIIP_RUN_PG_INSPECTOR_INTEGRATION") != "1" {
		t.Skip("opt-in PostgreSQL integration test")
	}
	password := os.Getenv("SIIP_QA_PG_PASSWORD")
	if password == "" {
		t.Fatal("SIIP_QA_PG_PASSWORD is required")
	}
	u := &url.URL{Scheme: "postgres", User: url.UserPassword("siip_laravel_clean", password), Host: "10.0.0.103:5432", Path: "/laravel_clean"}
	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()
	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal("database initialization failed")
	}
	defer db.Close()
	db.SetMaxOpenConns(2)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		t.Fatal("database connection failed")
	}
	var dbname, role string
	if err = db.QueryRowContext(ctx, `SELECT current_database(),current_user`).Scan(&dbname, &role); err != nil {
		t.Fatal("database identity query failed")
	}
	if dbname != "laravel_clean" || role != "siip_laravel_clean" {
		t.Fatalf("unexpected database identity: %s / %s", dbname, role)
	}
	var count int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='siip_mvp04_qa'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("QA schema not empty: count=%d", count)
	}
	// Cleanup is registered before any DDL; never touches public or the original SIIP database.
	defer func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		for _, stmt := range []string{`DROP TABLE IF EXISTS siip_mvp04_qa.m04e4_child`, `DROP TABLE IF EXISTS siip_mvp04_qa.m04e4_parent`} {
			if _, err := db.ExecContext(cleanCtx, stmt); err != nil {
				t.Errorf("fixture cleanup failed: %v", err)
			}
		}
	}()
	for _, stmt := range []string{
		`CREATE TABLE siip_mvp04_qa.m04e4_parent (id bigint PRIMARY KEY, code text NOT NULL UNIQUE)`,
		`CREATE TABLE siip_mvp04_qa.m04e4_child (parent_id bigint NOT NULL, seq integer NOT NULL, CONSTRAINT m04e4_child_pk PRIMARY KEY(parent_id,seq), CONSTRAINT m04e4_child_fk FOREIGN KEY(parent_id) REFERENCES siip_mvp04_qa.m04e4_parent(id))`,
	} {
		if _, err = db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("fixture creation failed: %v", err)
		}
	}
	parent, err := Inspect(ctx, db, "siip_mvp04_qa.m04e4_parent")
	if err != nil {
		t.Fatalf("parent inspect failed: %v", err)
	}
	child, err := Inspect(ctx, db, "siip_mvp04_qa.m04e4_child")
	if err != nil {
		t.Fatalf("child inspect failed: %v", err)
	}
	if len(parent.Columns) != 2 || len(child.Columns) != 2 {
		t.Fatalf("unexpected columns: parent=%d child=%d", len(parent.Columns), len(child.Columns))
	}
	found := map[string]bool{}
	for _, c := range parent.Constraints {
		if c.Type == "p" && reflect.DeepEqual(c.Columns, []string{"id"}) {
			found["parent_pk"] = true
		}
		if c.Type == "u" && reflect.DeepEqual(c.Columns, []string{"code"}) {
			found["unique"] = true
		}
	}
	for _, c := range child.Constraints {
		if c.Type == "p" && reflect.DeepEqual(c.Columns, []string{"parent_id", "seq"}) {
			found["composite_pk"] = true
		}
		if c.Type == "f" && reflect.DeepEqual(c.Columns, []string{"parent_id"}) && c.References != nil && c.References.Schema == "siip_mvp04_qa" && c.References.Table == "m04e4_parent" && reflect.DeepEqual(c.References.Columns, []string{"id"}) {
			found["fk"] = true
		}
	}
	for _, key := range []string{"parent_pk", "unique", "composite_pk", "fk"} {
		if !found[key] {
			t.Errorf("missing constraint %s", key)
		}
	}
	if _, err = Inspect(ctx, db, "siip_mvp04_qa.nonexistent_mvp04"); err == nil {
		t.Error("nonexistent table must fail")
	}
	if _, err = Inspect(ctx, db, "invalid-table"); err == nil {
		t.Error("invalid identifier must fail")
	}
}
