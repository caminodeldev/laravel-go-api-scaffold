package schema

import (
	"context"
	"database/sql"
	"fmt"
)

// enrichConstraints reads ordered key columns from pg_catalog, never by parsing
// pg_get_constraintdef. Composite primary/unique/foreign keys retain their order.
func enrichConstraints(ctx context.Context, db *sql.DB, table Table) (Table, error) {
	const query = `
 SELECT con.conname, con.contype::text, pos.n,
        source_att.attname,
        target_ns.nspname, target_rel.relname, target_att.attname
 FROM pg_constraint con
 JOIN pg_class source_rel ON source_rel.oid = con.conrelid
 JOIN pg_namespace source_ns ON source_ns.oid = source_rel.relnamespace
 JOIN LATERAL generate_subscripts(con.conkey, 1) AS pos(n) ON TRUE
 JOIN pg_attribute source_att ON source_att.attrelid = source_rel.oid
      AND source_att.attnum = con.conkey[pos.n]
 LEFT JOIN pg_class target_rel ON target_rel.oid = con.confrelid
 LEFT JOIN pg_namespace target_ns ON target_ns.oid = target_rel.relnamespace
 LEFT JOIN pg_attribute target_att ON target_att.attrelid = target_rel.oid
      AND target_att.attnum = con.confkey[pos.n]
 WHERE source_ns.nspname = $1 AND source_rel.relname = $2
   AND con.contype IN ('p', 'u', 'f')
 ORDER BY con.conname, pos.n`
	rows, err := db.QueryContext(ctx, query, table.Schema, table.Name)
	if err != nil {
		return table, err
	}
	defer rows.Close()
	indexes := make(map[string]int, len(table.Constraints))
	for i, c := range table.Constraints {
		indexes[c.Name] = i
	}
	for rows.Next() {
		var name, kind, source string
		var position int
		var targetSchema, targetTable, targetColumn sql.NullString
		if err := rows.Scan(&name, &kind, &position, &source, &targetSchema, &targetTable, &targetColumn); err != nil {
			return table, err
		}
		i, ok := indexes[name]
		if !ok {
			return table, fmt.Errorf("unknown constraint %q in catalog", name)
		}
		c := &table.Constraints[i]
		if c.Type != kind {
			return table, fmt.Errorf("constraint type mismatch for %q", name)
		}
		if position != len(c.Columns)+1 {
			return table, fmt.Errorf("nonsequential key columns for %q", name)
		}
		c.Columns = append(c.Columns, source)
		if kind == "f" {
			if !targetSchema.Valid || !targetTable.Valid || !targetColumn.Valid {
				return table, fmt.Errorf("missing referenced column for %q", name)
			}
			if c.References == nil {
				c.References = &Reference{Schema: targetSchema.String, Table: targetTable.String}
			}
			if c.References.Schema != targetSchema.String || c.References.Table != targetTable.String {
				return table, fmt.Errorf("inconsistent reference for %q", name)
			}
			c.References.Columns = append(c.References.Columns, targetColumn.String)
		}
	}
	if err := rows.Err(); err != nil {
		return table, err
	}
	for _, c := range table.Constraints {
		if (c.Type == "p" || c.Type == "u" || c.Type == "f") && len(c.Columns) == 0 {
			return table, fmt.Errorf("no key columns for %q", c.Name)
		}
	}
	return table, nil
}
