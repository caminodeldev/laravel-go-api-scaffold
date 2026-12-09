package schema

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

var identifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

type Column struct {
	Name     string         `json:"name"`
	DataType string         `json:"data_type"`
	UDTName  string         `json:"udt_name"`
	Nullable bool           `json:"nullable"`
	Default  sql.NullString `json:"-"`
}
type Constraint struct {
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	Definition string     `json:"definition"`
	Columns    []string   `json:"columns,omitempty"`
	References *Reference `json:"references,omitempty"`
}

// Reference describes the target of a foreign key, including composite keys.
type Reference struct {
	Schema  string   `json:"schema"`
	Table   string   `json:"table"`
	Columns []string `json:"columns"`
}
type Table struct {
	Schema      string       `json:"schema"`
	Name        string       `json:"name"`
	Columns     []Column     `json:"columns"`
	Constraints []Constraint `json:"constraints"`
}

func ParseTable(input string) (string, string, error) {
	parts := strings.Split(input, ".")
	if len(parts) != 2 || !identifier.MatchString(parts[0]) || !identifier.MatchString(parts[1]) {
		return "", "", fmt.Errorf("table must be schema.table using valid SQL identifiers")
	}
	return parts[0], parts[1], nil
}
func Inspect(ctx context.Context, db *sql.DB, qualified string) (Table, error) {
	s, n, err := ParseTable(qualified)
	if err != nil {
		return Table{}, err
	}
	t := Table{Schema: s, Name: n, Columns: []Column{}, Constraints: []Constraint{}}
	rows, err := db.QueryContext(ctx, `SELECT column_name, data_type, udt_name, is_nullable, column_default
 FROM information_schema.columns
 WHERE table_schema=$1 AND table_name=$2 ORDER BY ordinal_position`, s, n)
	if err != nil {
		return t, err
	}
	for rows.Next() {
		var c Column
		var nullable string
		if err = rows.Scan(&c.Name, &c.DataType, &c.UDTName, &nullable, &c.Default); err != nil {
			rows.Close()
			return t, err
		}
		c.Nullable = nullable == "YES"
		t.Columns = append(t.Columns, c)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return t, err
	}
	rows.Close()
	if len(t.Columns) == 0 {
		return t, fmt.Errorf("table %s not found or not visible", qualified)
	}
	rows, err = db.QueryContext(ctx, `SELECT con.conname, con.contype::text, pg_get_constraintdef(con.oid)
 FROM pg_constraint con JOIN pg_class rel ON rel.oid=con.conrelid
 JOIN pg_namespace ns ON ns.oid=rel.relnamespace
 WHERE ns.nspname=$1 AND rel.relname=$2 ORDER BY con.conname`, s, n)
	if err != nil {
		return t, err
	}
	defer rows.Close()
	for rows.Next() {
		var c Constraint
		if err = rows.Scan(&c.Name, &c.Type, &c.Definition); err != nil {
			return t, err
		}
		t.Constraints = append(t.Constraints, c)
	}
	if err = rows.Err(); err != nil {
		return t, err
	}
	// Release the first result set before querying the same connection pool.
	if err = rows.Close(); err != nil {
		return t, err
	}
	return enrichConstraints(ctx, db, t)
}
