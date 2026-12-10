// Package modelgen renders Laravel Go models from scaffold-inspect JSON.
package modelgen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"regexp"
	"strings"
	"unicode"
)

type Column struct {
	Name     string `json:"name"`
	DataType string `json:"data_type"`
	UDTName  string `json:"udt_name"`
	Nullable bool   `json:"nullable"`
}
type Reference struct {
	Schema  string   `json:"schema"`
	Table   string   `json:"table"`
	Columns []string `json:"columns"`
}

type Constraint struct {
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	Columns    []string   `json:"columns"`
	References *Reference `json:"references,omitempty"`
}

type Table struct {
	Schema      string       `json:"schema"`
	Name        string       `json:"name"`
	Columns     []Column     `json:"columns"`
	Constraints []Constraint `json:"constraints"`
}

var identifier = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
var initialisms = map[string]string{"id": "ID", "uuid": "UUID", "url": "URL", "api": "API", "mfa": "MFA", "ip": "IP", "json": "JSON", "http": "HTTP", "https": "HTTPS"}

func exported(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if x, ok := initialisms[p]; ok {
			parts[i] = x
			continue
		}
		if p == "" {
			continue
		}
		r := []rune(p)
		r[0] = unicode.ToUpper(r[0])
		parts[i] = string(r)
	}
	return strings.Join(parts, "")
}
func fieldType(c Column) (string, error) {
	var typ string
	switch c.UDTName {
	case "int2", "int4", "int8":
		typ = "int64"
	case "varchar", "text", "bpchar", "citext", "uuid", "name":
		typ = "string"
	case "bool":
		typ = "bool"
	case "timestamp", "timestamptz", "date":
		typ = "time.Time"
	case "float4", "float8":
		typ = "float64"
	default:
		return "", fmt.Errorf("unsupported PostgreSQL type %q for column %q", c.UDTName, c.Name)
	}
	if c.Nullable {
		return "*" + typ, nil
	}
	return typ, nil
}

// singularName provides conservative English table-name conversion.
func singularName(table string) string {
	switch table {
	case "people":
		return "person"
	case "status":
		return "status"
	}
	if strings.HasSuffix(table, "ies") && len(table) > 3 {
		return table[:len(table)-3] + "y"
	}
	if strings.HasSuffix(table, "sses") {
		return table[:len(table)-2]
	}
	if strings.HasSuffix(table, "s") && !strings.HasSuffix(table, "ss") {
		return table[:len(table)-1]
	}
	return table
}

// relationshipName uses the foreign-key column, avoiding ambiguous generic names.
func relationshipName(column string) string {
	base := strings.TrimPrefix(column, "id_")
	base = strings.TrimSuffix(base, "_id")
	if base == "" {
		return ""
	}
	return exported(base)
}

// sensitiveJSONField identifies credential material that must never be
// serialized by default. Matching is exact to avoid hiding unrelated fields.
func sensitiveJSONField(column string) bool {
	switch column {
	case "password", "password_hash", "password_digest", "password_salt",
		"mfa_secret", "mfa_recovery_codes", "mfa_backup_codes", "totp_secret",
		"two_factor_secret", "two_factor_recovery_codes", "remember_token",
		"api_token", "access_token", "refresh_token", "secret_key", "private_key",
		"client_secret", "recovery_token", "reset_token", "password_reset_token":
		return true
	default:
		return false
	}
}

// Generate accepts the JSON emitted by scaffold-inspect. It does not access a database.
// Options controls explicit naming behavior.
type Options struct{ SchemaPrefix bool }

// Generate retains existing naming defaults.
func Generate(data []byte) ([]byte, error) {
	return GenerateWithOptions(data, Options{})
}

// GenerateWithOptions supports schema-prefixed model and relation names.
func GenerateWithOptions(data []byte, opts Options) ([]byte, error) {
	var t Table
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("decode inspector JSON: %w", err)
	}
	if !identifier.MatchString(t.Schema) || !identifier.MatchString(t.Name) || len(t.Columns) == 0 {
		return nil, fmt.Errorf("invalid table metadata")
	}
	primary := ""
	primaryCount := 0
	for _, constraint := range t.Constraints {
		if constraint.Type != "p" {
			continue
		}
		primaryCount++
		if len(constraint.Columns) == 1 {
			primary = constraint.Columns[0]
		}
		if len(constraint.Columns) == 0 {
			return nil, fmt.Errorf("empty primary key")
		}
		for _, key := range constraint.Columns {
			found := false
			for _, col := range t.Columns {
				if col.Name == key {
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("primary key column %q not found", key)
			}
		}
	}
	if primaryCount > 1 {
		return nil, fmt.Errorf("multiple primary key constraints")
	}
	modelName := exported(singularName(t.Name))
	if opts.SchemaPrefix {
		modelName = exported(t.Schema) + modelName
	}
	var b bytes.Buffer
	fmt.Fprintln(&b, "package models")
	fields := make([]string, 0, len(t.Columns))
	seen := make(map[string]bool)
	usesTime := false
	for _, c := range t.Columns {
		if !identifier.MatchString(c.Name) {
			return nil, fmt.Errorf("invalid column name %q", c.Name)
		}
		name := exported(c.Name)
		if primaryCount == 1 && primary != "" {
			if c.Name == primary {
				name = "ID"
			} else if name == "ID" {
				name = "IDColumn"
			}
		}
		if seen[name] {
			return nil, fmt.Errorf("duplicate field %q", name)
		}
		seen[name] = true
		typ, err := fieldType(c)
		if err != nil {
			return nil, err
		}
		if strings.Contains(typ, "time.Time") {
			usesTime = true
		}
		jsonName := c.Name
		if sensitiveJSONField(c.Name) {
			jsonName = "-"
		}
		fields = append(fields, fmt.Sprintf("%s %s `json:%q db:%q`", name, typ, jsonName, c.Name))
	}
	// Only simple foreign keys can be represented by Laravel Go belongs_to.
	// Composite constraints remain in metadata, never synthesized as an id.
	columnNames := make(map[string]bool, len(t.Columns))
	for _, c := range t.Columns {
		columnNames[c.Name] = true
	}
	for _, c := range t.Constraints {
		if c.Type != "f" || c.References == nil {
			continue
		}
		if len(c.Columns) != 1 || len(c.References.Columns) != 1 {
			continue
		}
		fk, pk := c.Columns[0], c.References.Columns[0]
		if !columnNames[fk] || !identifier.MatchString(pk) || !identifier.MatchString(c.References.Table) || !identifier.MatchString(c.References.Schema) {
			return nil, fmt.Errorf("invalid foreign key metadata %q", c.Name)
		}
		name := relationshipName(fk)
		if name == "" {
			return nil, fmt.Errorf("cannot name relationship for %q", fk)
		}
		if seen[name] {
			return nil, fmt.Errorf("relationship field collision %q", name)
		}
		seen[name] = true
		target := exported(singularName(c.References.Table))
		if opts.SchemaPrefix {
			target = exported(c.References.Schema) + target
		}
		fields = append(fields, fmt.Sprintf("%s *%s `json:%q model:%q`", name, target, strings.ToLower(strings.TrimPrefix(fk, "id_"))+",omitempty", "belongs_to,foreign_key="+fk+",owner_key="+pk))
	}
	if usesTime {
		fmt.Fprintln(&b, "import \"time\"")
	}
	fmt.Fprintf(&b, "\n// %s maps %s.%s. Generated by laravel-go-api-scaffold.\ntype %s struct {\n", modelName, t.Schema, t.Name, modelName)
	for _, field := range fields {
		fmt.Fprintln(&b, field)
	}
	fmt.Fprintf(&b, "}\n\nfunc (%s) TableName() string { return %q }\n", modelName, t.Schema+"."+t.Name)
	out, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated code: %w", err)
	}
	return out, nil
}
