package dtogen

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const validationFixture = `package models
import "time"
type User struct {
 ID int64 ` + "`json:\"id\"`" + `
 Name string ` + "`json:\"name\"`" + `
 Email string ` + "`json:\"email\"`" + `
 Age int64 ` + "`json:\"age\"`" + `
 Nickname *string ` + "`json:\"nickname\"`" + `
 CreatedAt time.Time ` + "`json:\"created_at\"`" + `
 PasswordHash string ` + "`json:\"password_hash\"`" + `
}
`
const validationRules = `{
 "name":{"required_on_create":true,"min_length":2,"max_length":60},
 "email":{"required_on_create":true,"format":"email"},
 "age":{"min":0,"max":120},
 "nickname":{"nullable":true,"max_length":30}
}`

func validationOpts() Options {
	return Options{Model: "User", Fields: []string{"ID", "Name", "Email", "Age", "Nickname", "CreatedAt"}}
}
func TestGenerateValidatedSource(t *testing.T) {
	out, err := GenerateValidated([]byte(validationFixture), validationOpts(), []byte(validationRules))
	if err != nil {
		t.Fatal(err)
	}
	for _, expect := range []string{"type UserResource struct", "type UserInput struct", "UserPatchField[string]", "UserPatchField[int64]", "IsSet() bool", "IsNull() bool", "ValidateCreate()", "ValidatePatch()", "unknown field", "duplicate field", "utf8.RuneCountInString", "mail.ParseAddress"} {
		if !strings.Contains(string(out), expect) {
			t.Fatalf("missing %q", expect)
		}
	}
	for _, forbidden := range []string{"PasswordHash", "CreatedAt UserPatchField", "ID UserPatchField"} {
		if strings.Contains(string(out), forbidden) {
			t.Fatalf("found forbidden %s", forbidden)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "resource.go", out, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
}
func TestValidationRulesRejectUnsafe(t *testing.T) {
	cases := []string{
		`{}`,
		`{"password_hash":{"required_on_create":true}}`,
		`{"created_at":{"required_on_create":true}}`,
		`{"age":{"min_length":4}}`,
		`{"name":{"min":0}}`,
		`{"name":{"format":"uri"}}`,
		`{"age":{"min":121,"max":100}}`,
		`{"name":{"required_on_create":true,"nullable":true}}`,
		`{"name":{"max_length":-1}}`,
		`{"name":{"min_length":8,"max_length":4}}`,
		`{"name":{"mystery":true}}`,
		`{"age":{"min":1.25}}`,
		`{"age":{"max":9223372036854775808}}`,
		`null`, `[]`, `{"name":{}} true`,
	}
	for _, raw := range cases {
		if _, err := GenerateValidated([]byte(validationFixture), validationOpts(), []byte(raw)); err == nil {
			t.Errorf("accepted invalid rule %s", raw)
		}
	}
}
func TestValidationDeterministic(t *testing.T) {
	a, err := GenerateValidated([]byte(validationFixture), validationOpts(), []byte(validationRules))
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateValidated([]byte(validationFixture), Options{Model: "User", Fields: []string{"Nickname", "Age", "Name", "CreatedAt", "Email", "ID"}}, []byte(validationRules))
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatal("nondeterministic source")
	}
}

// Compile and exercise generated code using the actual standard library, not a
// source-text assertion. Does not require PostgreSQL or a Laravel instance.
func TestGeneratedValidationRuntime(t *testing.T) {
	if testing.Short() {
		t.Skip("runtime generated package QA")
	}
	out, err := GenerateValidated([]byte(validationFixture), validationOpts(), []byte(validationRules))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/dtogen-validation-runtime\n\ngo 1.23\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "resource.go"), out, 0600); err != nil {
		t.Fatal(err)
	}
	runtimeTest := `package resources
import (
 "encoding/json"
 "strings"
 "testing"
)
func codes(errs []UserValidationError) string {s:="";for _,e:=range errs{s+=e.Field+":"+e.Rule+","};return s}
func TestJSONTriState(t *testing.T) {
 var x UserInput
 if err:=json.Unmarshal([]byte("{}"),&x);err!=nil{t.Fatal(err)}
 if x.Name.IsSet()||x.Nickname.IsSet(){t.Fatal("absent field read as set")}
 if len(x.ValidatePatch())!=0{t.Fatal("patch wrongly requires fields")}
 if got:=codes(x.ValidateCreate());!strings.Contains(got,"name:required")||!strings.Contains(got,"email:required"){t.Fatalf("missing create required: %s",got)}
 if err:=json.Unmarshal([]byte("{\"name\":null,\"nickname\":null}"),&x);err!=nil{t.Fatal(err)}
 if !x.Name.IsSet()||!x.Name.IsNull()||!x.Nickname.IsNull(){t.Fatal("null not distinguished")}
 if got:=codes(x.ValidatePatch());!strings.Contains(got,"name:null")||strings.Contains(got,"nickname:null"){t.Fatalf("nullable mismatch: %s",got)}
 if err:=json.Unmarshal([]byte("{\"name\":\"Ana\",\"age\":0,\"nickname\":\"\"}"),&x);err!=nil{t.Fatal(err)}
 if x.Name.IsNull()||!x.Name.IsSet(){t.Fatal("value not distinguished")}
 if val,ok:=x.Age.Value();!ok||val!=0 {t.Fatal("zero value should be present")}
 if val,ok:=x.Nickname.Value();!ok||val!="" {t.Fatal("empty string should be present")}
 if len(x.ValidatePatch())!=0{t.Fatalf("valid patch rejected: %+v",x.ValidatePatch())}
 if err:=json.Unmarshal([]byte("{}"),&x);err!=nil{t.Fatal(err)}
 if x.Name.IsSet(){t.Fatal("stale state retained after unmarshal")}
}
func TestInvalidPayloads(t *testing.T){
 for _,payload:=range []string{
  "{\"unknown\":1}","{\"created_at\":1}","{\"password_hash\":\"x\"}",
  "{\"name\":\"A\",\"name\":\"B\"}","{\"Name\":\"A\"}",
  "{\"age\":\"12\"}","{\"name\":false}","[]", "null", "{} {}",
 }{
  var x UserInput; if err:=json.Unmarshal([]byte(payload),&x);err==nil{t.Errorf("accepted %s",payload)}
 }
}
func TestValidationRules(t *testing.T){
 cases:=[]struct{payload string; expect []string}{
  {"{\"name\":\" \"}",[]string{"name:required","name:min_length"}},
  {"{\"name\":\"ñ\"}",[]string{"name:min_length"}},
  {"{\"name\":\"\"}",[]string{"name:required","name:min_length"}},
  {"{\"email\":\"bad\"}",[]string{"email:email"}},
  {"{\"age\":-1}",[]string{"age:min"}},
  {"{\"age\":121}",[]string{"age:max"}},
  {"{\"nickname\":\"1234567890123456789012345678901\"}",[]string{"nickname:max_length"}},
 }
 for _,c:=range cases {var x UserInput;if err:=json.Unmarshal([]byte(c.payload),&x);err!=nil{t.Fatal(err)};got:=codes(x.ValidateCreate());for _,want:=range c.expect {if !strings.Contains(got,want){t.Errorf("%s missing %s from %s",c.payload,want,got)}}}
 var valid UserInput
 if err:=json.Unmarshal([]byte("{\"name\":\"Ana\",\"email\":\"ana@example.com\",\"age\":21}"),&valid);err!=nil{t.Fatal(err)}
 if len(valid.ValidateCreate())!=0{t.Fatalf("valid create rejected: %+v",valid.ValidateCreate())}
}
`
	if err := os.WriteFile(filepath.Join(dir, "resource_test.go"), []byte(runtimeTest), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-count=1", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOSUMDB=off", "GOTOOLCHAIN=local")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated runtime QA failed: %s\n%s", err, output)
	}
}
func TestRulesJSONNumberDecode(t *testing.T) {
	rules, e := readRules([]byte(`{"age":{"min":0,"max":120}}`))
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := any(*rules["age"].Min).(json.Number); !ok {
		t.Fatal("number not preserved")
	}
}
