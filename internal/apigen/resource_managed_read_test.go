package apigen

import (
	"encoding/json"
	"strings"
	"testing"
)

// Regression: audit timestamps may be read, never permitted by generic mutation policy.
func TestManagedColumnsAllowedOnlyInExplicitGETProjection(t *testing.T) {
	// Extend the repository's known-good resource fixture rather than guessing inspector schema.
	var doc map[string]any
	if err := json.Unmarshal([]byte(resourceFixture), &doc); err != nil {
		t.Fatal(err)
	}
	columns, ok := doc["columns"].([]any)
	if !ok {
		t.Fatal("fixture missing columns")
	}
	for _, name := range []string{"email", "created_at", "updated_at", "password", "remember_token"} {
		columns = append(columns, map[string]any{"name": name, "udt_name": "text", "nullable": true})
	}
	doc["columns"] = columns
	fixture, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	code, err := GenerateResourceHandlers(fixture, Options{AppModule: "example.com/app"}, []string{"id", "name", "email", "created_at", "updated_at"})
	if err != nil {
		t.Fatalf("explicit GET timestamps rejected: %v", err)
	}
	generated := string(code)
	for _, want := range []string{"CreatedAt: row.CreatedAt", "UpdatedAt: row.UpdatedAt"} {
		if !strings.Contains(generated, want) {
			t.Fatalf("missing GET projection %q", want)
		}
	}
	for _, forbidden := range []string{"password", "remember_token", "password_hash", "api_token", "deleted_at"} {
		if !forbiddenResourceColumn(forbidden) {
			t.Fatalf("sensitive read field accepted: %q", forbidden)
		}
	}
	for _, managed := range []string{"created_at", "updated_at", "deleted_at"} {
		if !forbiddenWriteColumn(managed) {
			t.Fatalf("managed write field accepted: %q", managed)
		}
	}
	for _, forbidden := range []string{"password", "remember_token", "deleted_at"} {
		if _, err := GenerateResourceHandlers(fixture, Options{AppModule: "example.com/app"}, []string{"id", forbidden}); err == nil {
			t.Fatalf("GET exposed protected field %q", forbidden)
		}
	}
}
