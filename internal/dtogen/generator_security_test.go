package dtogen

import (
	"strings"
	"testing"
)

func TestSensitiveGoFieldNameCannotBeAliased(t *testing.T) {
	src := `package models
 type Account struct {
 ID int64 ` + "`json:\"public_id\"`" + `
 Name string ` + "`json:\"name\"`" + `
 PasswordHash string ` + "`json:\"safe_display\"`" + `
 ApiKey string ` + "`json:\"presentation\"`" + `
 }`
	for _, field := range []string{"PasswordHash", "ApiKey"} {
		_, err := Generate([]byte(src), Options{Model: "Account", Fields: []string{"Name", field}})
		if err == nil {
			t.Errorf("sensitive Go field %s accepted via JSON alias", field)
		}
	}
	out, err := Generate([]byte(src), Options{Model: "Account", Fields: []string{"Name", "ID"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "ID *int64") {
		t.Fatal("managed ID field accepted as writable through alias")
	}
}
