package modelgen

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"regexp"
	"sort"
	"strings"
)

// AdvancedOptions enables independent, opt-in features. Nothing is inferred
// from table names alone: relationships require a complete catalog of FK metadata.
type AdvancedOptions struct {
	SchemaPrefix bool
	SoftDelete   bool
}

type advancedColumn struct {
	Name     string `json:"name"`
	UDTName  string `json:"udt_name"`
	Nullable bool   `json:"nullable"`
}
type advancedReference struct {
	Schema  string   `json:"schema"`
	Table   string   `json:"table"`
	Columns []string `json:"columns"`
}
type advancedConstraint struct {
	Type       string             `json:"type"`
	Columns    []string           `json:"columns"`
	References *advancedReference `json:"references"`
}
type advancedTable struct {
	Schema      string               `json:"schema"`
	Name        string               `json:"name"`
	Columns     []advancedColumn     `json:"columns"`
	Constraints []advancedConstraint `json:"constraints"`
}
type advancedRelation struct{ Name, TypeName, Kind, Tag string }

var advancedID = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

func advancedName(t advancedTable, prefix bool) string {
	out := exported(singularName(t.Name))
	if prefix {
		out = exported(t.Schema) + out
	}
	return out
}
func qualified(t advancedTable) string { return t.Schema + "." + t.Name }
func advancedColumns(t advancedTable) map[string]bool {
	cols := map[string]bool{}
	for _, c := range t.Columns {
		cols[c.Name] = true
	}
	return cols
}
func advancedPK(t advancedTable) (string, bool) {
	for _, c := range t.Constraints {
		if c.Type == "p" && len(c.Columns) == 1 {
			return c.Columns[0], true
		}
	}
	return "", false
}
func advancedUnique(t advancedTable, column string) bool {
	for _, c := range t.Constraints {
		if (c.Type == "u" || c.Type == "p") && len(c.Columns) == 1 && c.Columns[0] == column {
			return true
		}
	}
	return false
}
func advancedFKs(t advancedTable) []advancedConstraint {
	result := []advancedConstraint{}
	for _, c := range t.Constraints {
		if c.Type != "f" || c.References == nil || len(c.Columns) != 1 || len(c.References.Columns) != 1 {
			continue
		}
		result = append(result, c)
	}
	return result
}
func isPivot(t advancedTable) ([]advancedConstraint, bool) {
	fs := advancedFKs(t)
	if len(fs) != 2 || len(t.Constraints) == 0 || fs[0].Columns[0] == fs[1].Columns[0] {
		return nil, false
	}
	if qualified(advancedTable{Schema: fs[0].References.Schema, Name: fs[0].References.Table}) == qualified(advancedTable{Schema: fs[1].References.Schema, Name: fs[1].References.Table}) {
		return nil, false
	}
	cols := advancedColumns(t)
	if len(cols) != 2 || !cols[fs[0].Columns[0]] || !cols[fs[1].Columns[0]] {
		return nil, false
	}
	uniquePair := false
	for _, c := range t.Constraints {
		if (c.Type == "p" || c.Type == "u") && len(c.Columns) == 2 &&
			((c.Columns[0] == fs[0].Columns[0] && c.Columns[1] == fs[1].Columns[0]) || (c.Columns[1] == fs[0].Columns[0] && c.Columns[0] == fs[1].Columns[0])) {
			uniquePair = true
		}
	}
	return fs, uniquePair
}
func advancedStruct(src []byte, name string) (*ast.StructType, int, map[string]bool, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "generated.go", src, 0)
	if err != nil {
		return nil, 0, nil, err
	}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range gen.Specs {
			ts, ok := s.(*ast.TypeSpec)
			if !ok || ts.Name.Name != name {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return nil, 0, nil, fmt.Errorf("%s is not a struct", name)
			}
			seen := map[string]bool{}
			for _, field := range st.Fields.List {
				for _, n := range field.Names {
					seen[n.Name] = true
				}
			}
			return st, fs.Position(st.Fields.Closing).Offset, seen, nil
		}
	}
	return nil, 0, nil, fmt.Errorf("generated model type %s not found", name)
}

// GenerateEnhanced adds inverse and pivot relationships from an explicit
// inspector catalog. It does not execute SQL or register HTTP routes.
// SoftDelete helpers are explicit, not a claim of native ORM global scopes.
func GenerateEnhanced(raw, catalog []byte, opts AdvancedOptions) ([]byte, error) {
	base, err := GenerateWithOptions(raw, Options{SchemaPrefix: opts.SchemaPrefix})
	if err != nil {
		return nil, err
	}
	var target advancedTable
	if err = json.Unmarshal(raw, &target); err != nil {
		return nil, fmt.Errorf("target metadata: %w", err)
	}
	if !advancedID.MatchString(target.Schema) || !advancedID.MatchString(target.Name) {
		return nil, errors.New("invalid target identifier")
	}
	var tables []advancedTable
	if len(catalog) > 0 {
		if err = json.Unmarshal(catalog, &tables); err != nil {
			return nil, fmt.Errorf("catalog: %w", err)
		}
		if len(tables) == 0 {
			return nil, errors.New("catalog cannot be empty")
		}
		found := false
		seenTables := map[string]bool{}
		for _, t := range tables {
			if !advancedID.MatchString(t.Schema) || !advancedID.MatchString(t.Name) {
				return nil, errors.New("invalid catalog identifier")
			}
			id := qualified(t)
			if seenTables[id] {
				return nil, fmt.Errorf("duplicate catalog table %s", id)
			}
			seenTables[id] = true
			if id == qualified(target) {
				found = true
				actual := advancedColumns(t)
				expected := advancedColumns(target)
				if len(actual) != len(expected) {
					return nil, errors.New("catalog target columns differ")
				}
				for k := range expected {
					if !actual[k] {
						return nil, errors.New("catalog target columns differ")
					}
				}
			}
		}
		if !found {
			return nil, fmt.Errorf("target %s not in catalog", qualified(target))
		}
	}
	name := advancedName(target, opts.SchemaPrefix)
	_, closing, existing, err := advancedStruct(base, name)
	if err != nil {
		return nil, err
	}
	var relations []advancedRelation
	validSimpleFK := func(fk advancedConstraint, t advancedTable) bool {
		return fk.References != nil && fk.References.Schema == target.Schema && fk.References.Table == target.Name &&
			advancedColumns(t)[fk.Columns[0]] && advancedColumns(target)[fk.References.Columns[0]]
	}
	for _, child := range tables {
		// A strictly modeled join table is used as a pivot, not a has_many child.
		if _, pivot := isPivot(child); pivot {
			continue
		}
		childFKs := []advancedConstraint{}
		for _, fk := range advancedFKs(child) {
			if validSimpleFK(fk, child) {
				childFKs = append(childFKs, fk)
			}
		}
		for _, fk := range childFKs {
			modelName := advancedName(child, opts.SchemaPrefix)
			relationName := exported(child.Name)
			if advancedUnique(child, fk.Columns[0]) {
				relationName = modelName
			}
			if len(childFKs) > 1 || child.Schema != target.Schema {
				relationName += "By" + exported(fk.Columns[0])
			}
			kind := "has_many"
			goType := "[]" + modelName
			if advancedUnique(child, fk.Columns[0]) {
				kind = "has_one"
				goType = "*" + modelName
			}
			if child.Schema == target.Schema && child.Name == target.Name {
				relationName += "Children"
			}
			tag := fmt.Sprintf("%s,foreign_key=%s,local_key=%s", kind, fk.Columns[0], fk.References.Columns[0])
			relations = append(relations, advancedRelation{Name: relationName, TypeName: goType, Kind: kind, Tag: tag})
		}
	}
	for _, pivot := range tables {
		fks, isJoin := isPivot(pivot)
		if !isJoin {
			continue
		}
		for side := 0; side < 2; side++ {
			owner, other := fks[side], fks[1-side]
			if owner.References.Schema != target.Schema || owner.References.Table != target.Name {
				continue
			}
			var related *advancedTable
			for i := range tables {
				if tables[i].Schema == other.References.Schema && tables[i].Name == other.References.Table {
					related = &tables[i]
					break
				}
			}
			if related == nil || !advancedColumns(target)[owner.References.Columns[0]] || !advancedColumns(*related)[other.References.Columns[0]] {
				continue
			}
			// Use pivot only when both owner/related columns are the ORM primary keys.
			ownerPK, ownerOK := advancedPK(target)
			relPK, relOK := advancedPK(*related)
			if !ownerOK || !relOK || ownerPK != owner.References.Columns[0] || relPK != other.References.Columns[0] {
				continue
			}
			m := advancedName(*related, opts.SchemaPrefix)
			relName := exported(related.Name)
			// PostgreSQL schema qualification is explicit, avoiding search_path ambiguity.
			tag := fmt.Sprintf("belongs_to_many,table=%s,parent_column=%s,related_column=%s", qualified(pivot), owner.Columns[0], other.Columns[0])
			relations = append(relations, advancedRelation{Name: relName, TypeName: "[]" + m, Kind: "belongs_to_many", Tag: tag})
		}
	}
	sort.Slice(relations, func(i, j int) bool {
		if relations[i].Name == relations[j].Name {
			return relations[i].Tag < relations[j].Tag
		}
		return relations[i].Name < relations[j].Name
	})
	var b strings.Builder
	for _, r := range relations {
		if existing[r.Name] {
			return nil, fmt.Errorf("ambiguous or duplicate relation name %s; manual naming required", r.Name)
		}
		existing[r.Name] = true
		// Relationships are never implicitly serialized: DTOs own API exposure.
		fmt.Fprintf(&b, "\n\t%s %s `json:\"-\" model:\"%s\"`", r.Name, r.TypeName, r.Tag)
	}
	out := append([]byte(nil), base[:closing]...)
	out = append(out, []byte(b.String())...)
	out = append(out, base[closing:]...)
	if opts.SoftDelete {
		var sd *advancedColumn
		for i := range target.Columns {
			if target.Columns[i].Name == "deleted_at" {
				sd = &target.Columns[i]
				break
			}
		}
		if sd == nil || !sd.Nullable || (sd.UDTName != "timestamp" && sd.UDTName != "timestamptz") {
			return nil, errors.New("soft delete requires nullable timestamp/timestamptz deleted_at")
		}
		// The underlying ORM currently does not implement implicit soft deletes.
		// Explicit helpers prevent model.Delete from being misrepresented.
		helper := fmt.Sprintf(`
// Active%[1]s restricts reads to non-deleted records. Use explicitly.
func Active%[1]s() *model.Builder[%[1]s] { return model.Query[%[1]s]().WhereNull("deleted_at") }

// SoftDelete%[1]s records deleted_at, without invoking a physical DELETE.
func SoftDelete%[1]s(ctx context.Context, record *%[1]s) error {
    if record == nil { return errors.New("soft delete record is nil") }
    return model.Update(ctx,record,db.Values{"deleted_at":time.Now().UTC()})
}

// Restore%[1]s clears deleted_at. Authorization is the caller's responsibility.
func Restore%[1]s(ctx context.Context, record *%[1]s) error {
    if record == nil { return errors.New("restore record is nil") }
    return model.Update(ctx,record,db.Values{"deleted_at":nil})
}
`, name)
		out = append(out, []byte(helper)...)
		out = []byte(strings.Replace(string(out), "package models\n", "package models\n\nimport (\n\"context\"\n\"errors\"\n\"go.laravel.com/db\"\n\"go.laravel.com/model\"\n)\n", 1))
	}
	formatted, err := format.Source(out)
	if err != nil {
		return nil, fmt.Errorf("format advanced model: %w", err)
	}
	return formatted, nil
}
