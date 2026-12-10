package modelgen

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestGEN02D1SensitiveJSONTags(t *testing.T) {
	sensitive := []string{"password", "password_hash", "password_digest", "password_salt", "mfa_secret", "mfa_recovery_codes", "mfa_backup_codes", "totp_secret", "two_factor_secret", "two_factor_recovery_codes", "remember_token", "api_token", "access_token", "refresh_token", "secret_key", "private_key", "client_secret", "recovery_token", "reset_token", "password_reset_token"}
	ordinary := []string{"id", "email", "mfa_enabled", "password_changed_at", "token_count", "private_key_updated_at"}
	var cols []Column
	for _, name := range append(append([]string{}, sensitive...), ordinary...) {
		cols = append(cols, Column{Name: name, UDTName: "text"})
	}
	payload, err := json.Marshal(Table{Schema: "core", Name: "users", Columns: cols})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generate(payload)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "generated.go", out, 0)
	if err != nil {
		t.Fatal(err)
	}
	tags := map[string]string{}
	ast.Inspect(file, func(n ast.Node) bool {
		field, ok := n.(*ast.Field)
		if !ok || len(field.Names) == 0 || field.Tag == nil {
			return true
		}
		tags[field.Names[0].Name] = strings.Trim(field.Tag.Value, "`")
		return true
	})
	for _, name := range sensitive {
		field := exported(name)
		tag := tags[field]
		if !strings.Contains(tag, `json:"-"`) || !strings.Contains(tag, `db:"`+name+`"`) {
			t.Errorf("sensitive %s: unexpected tag %q", name, tag)
		}
	}
	for _, name := range ordinary {
		field := exported(name)
		tag := tags[field]
		if !strings.Contains(tag, `json:"`+name+`"`) || !strings.Contains(tag, `db:"`+name+`"`) {
			t.Errorf("ordinary %s: unexpected tag %q", name, tag)
		}
	}
}

func TestGEN02D1JSONSerialization(t *testing.T) {
	// Mirror the struct tags produced by Generate to verify encoding/json behavior.
	type generatedUser struct {
		Email         string `json:"email" db:"email"`
		PasswordHash  string `json:"-" db:"password_hash"`
		MFASecret     string `json:"-" db:"mfa_secret"`
		RememberToken string `json:"-" db:"remember_token"`
	}
	data, err := json.Marshal(generatedUser{Email: "test@example.org", PasswordHash: "secret-password", MFASecret: "secret-mfa", RememberToken: "secret-remember"})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"email":"test@example.org"}` {
		t.Fatalf("unexpected serialized JSON: %s", data)
	}
}
