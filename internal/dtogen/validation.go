package dtogen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"math/big"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// ValidationRule is applied to the JSON-named writable field. An omitted rule
// never makes a field mandatory. Null is rejected unless nullable is true.
type ValidationRule struct {
	RequiredOnCreate bool         `json:"required_on_create"`
	Nullable         bool         `json:"nullable"`
	MinLength        *int         `json:"min_length"`
	MaxLength        *int         `json:"max_length"`
	Min              *json.Number `json:"min"`
	Max              *json.Number `json:"max"`
	Format           string       `json:"format"`
}

type validationField struct {
	Name string
	JSON string
	Type string
	Rule ValidationRule
}

// GenerateValidated opts in to strict tri-state JSON inputs and declarative
// validation. Generate (without -rules) retains the MVP-02A API verbatim.
func GenerateValidated(source []byte, opts Options, rulesJSON []byte) ([]byte, error) {
	base, err := Generate(source, opts)
	if err != nil {
		return nil, err
	}
	rules, err := readRules(rulesJSON)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, "dto_generated.go", base, 0)
	if err != nil {
		return nil, err
	}
	var resource *ast.GenDecl
	var fields []validationField
	for _, decl := range parsed.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			switch typeSpec.Name.Name {
			case opts.Model + "Resource":
				resource = gen
			case opts.Model + "Input":
				st, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
					return nil, fmt.Errorf("generated input is not a struct")
				}
				for _, sf := range st.Fields.List {
					if len(sf.Names) != 1 || sf.Tag == nil {
						return nil, fmt.Errorf("unexpected generated input field")
					}
					var b bytes.Buffer
					if err := printer.Fprint(&b, fset, sf.Type); err != nil {
						return nil, err
					}
					typ := strings.TrimPrefix(b.String(), "*")
					jsonName := strings.Split(reflect.StructTag(strings.Trim(sf.Tag.Value, "`")).Get("json"), ",")[0]
					fields = append(fields, validationField{Name: sf.Names[0].Name, JSON: jsonName, Type: typ})
				}
			}
		}
	}
	if resource == nil || len(fields) == 0 {
		return nil, fmt.Errorf("missing generated resource or writable input")
	}
	selected := make(map[string]int, len(fields))
	for i, f := range fields {
		selected[f.JSON] = i
	}
	for name, rule := range rules {
		i, ok := selected[name]
		if !ok {
			return nil, fmt.Errorf("validation rule for unknown or non-writable field %q", name)
		}
		if err := checkRule(fields[i].Type, rule); err != nil {
			return nil, fmt.Errorf("invalid rule for %s: %w", name, err)
		}
		fields[i].Rule = rule
	}
	sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
	var body strings.Builder
	if err := printer.Fprint(&body, fset, resource); err != nil {
		return nil, err
	}
	body.WriteString("\n\n")
	model := opts.Model
	fmt.Fprintf(&body, "// %sPatchField preserves absent, explicit null and concrete JSON values.\n", model)
	fmt.Fprintf(&body, "type %sPatchField[T any] struct { set bool; null bool; value T }\n", model)
	fmt.Fprintf(&body, "func (f *%sPatchField[T]) UnmarshalJSON(data []byte) error {\n", model)
	body.WriteString("f.set = true\nf.null = bytes.Equal(bytes.TrimSpace(data), []byte(\"null\"))\nvar zero T\nf.value = zero\nif f.null {return nil}\nreturn json.Unmarshal(data, &f.value)\n}\n")
	fmt.Fprintf(&body, "func (f %sPatchField[T]) IsSet() bool {return f.set}\n", model)
	fmt.Fprintf(&body, "func (f %sPatchField[T]) IsNull() bool {return f.set && f.null}\n", model)
	fmt.Fprintf(&body, "func (f %sPatchField[T]) Value() (T,bool) {return f.value, f.set && !f.null}\n", model)
	fmt.Fprintf(&body, "// %sInput accepts only the allowlisted JSON keys; unknown and duplicate keys are rejected.\n", model)
	fmt.Fprintf(&body, "type %sInput struct {\n", model)
	for _, f := range fields {
		fmt.Fprintf(&body, "%s %sPatchField[%s] `json:%q`\n", f.Name, model, f.Type, f.JSON)
	}
	body.WriteString("}\n")
	fmt.Fprintf(&body, "func (in *%sInput) UnmarshalJSON(data []byte) error {\n", model)
	body.WriteString("dec := json.NewDecoder(bytes.NewReader(data))\nstart,err:=dec.Token()\nif err!=nil{return err}\nif start!=json.Delim('{'){return fmt.Errorf(\"expected JSON object\")}\n")
	fmt.Fprintf(&body, "var parsed %sInput\n", model)
	body.WriteString("seen:=map[string]bool{}\nfor dec.More() {\nkeyToken,err:=dec.Token()\nif err!=nil{return err}\nkey,ok:=keyToken.(string)\nif !ok{return fmt.Errorf(\"invalid JSON key\")}\nif seen[key]{return fmt.Errorf(\"duplicate field %q\",key)}\nseen[key]=true\nvar raw json.RawMessage\nif err:=dec.Decode(&raw);err!=nil{return err}\nswitch key {\n")
	for _, f := range fields {
		fmt.Fprintf(&body, "case %q: if err:=json.Unmarshal(raw,&parsed.%s);err!=nil{return fmt.Errorf(%q+\": %%w\",err)}\n", f.JSON, f.Name, f.JSON)
	}
	body.WriteString("default: return fmt.Errorf(\"unknown field %q\",key)\n}\n}\nend,err:=dec.Token()\nif err!=nil{return err}\nif end!=json.Delim('}') {return fmt.Errorf(\"expected object end\")}\nvar trailing any\nif err:=dec.Decode(&trailing);err!=io.EOF {if err==nil{return fmt.Errorf(\"trailing JSON value\")} ;return err}\n*in=parsed\nreturn nil\n}\n")
	fmt.Fprintf(&body, "type %sValidationError struct { Field string `json:\"field\"`; Rule string `json:\"rule\"`; Message string `json:\"message\"` }\n", model)
	fmt.Fprintf(&body, "func (e %sValidationError) Error() string {return e.Field+\": \"+e.Message}\n", model)
	fmt.Fprintf(&body, "func (in %sInput) ValidateCreate() []%sValidationError {return in.validate(true)}\n", model, model)
	fmt.Fprintf(&body, "func (in %sInput) ValidatePatch() []%sValidationError {return in.validate(false)}\n", model, model)
	fmt.Fprintf(&body, "func (in %sInput) validate(create bool) []%sValidationError {\n", model, model)
	fmt.Fprintf(&body, "var errs []%sValidationError\n", model)
	for _, f := range fields {
		writeFieldValidation(&body, model, f)
	}
	body.WriteString("return errs\n}\n")

	pkg := parsed.Name.Name
	needsTime := bytes.Contains(base, []byte("time.Time"))
	needsStrings, needsUTF8, needsMail := false, false, false
	for _, f := range fields {
		r := f.Rule
		if r.RequiredOnCreate && f.Type == "string" {
			needsStrings = true
		}
		if r.MinLength != nil || r.MaxLength != nil {
			needsUTF8 = true
		}
		if r.Format == "email" {
			needsMail = true
		}
	}
	imports := []string{"bytes", "encoding/json", "fmt", "io"}
	if needsTime {
		imports = append(imports, "time")
	}
	if needsStrings {
		imports = append(imports, "strings")
	}
	if needsUTF8 {
		imports = append(imports, "unicode/utf8")
	}
	if needsMail {
		imports = append(imports, "net/mail")
	}
	sort.Strings(imports)
	var out strings.Builder
	fmt.Fprintf(&out, "// Code generated by laravel-go-api-scaffold. DO NOT EDIT.\npackage %s\n\nimport (\n", pkg)
	for _, imp := range imports {
		fmt.Fprintf(&out, "%q\n", imp)
	}
	out.WriteString(")\n\n")
	out.WriteString(body.String())
	formatted, err := format.Source([]byte(out.String()))
	if err != nil {
		return nil, fmt.Errorf("format validated resource: %w", err)
	}
	return formatted, nil
}

func readRules(raw []byte) (map[string]ValidationRule, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("empty validation rules")
	}
	var rules map[string]ValidationRule
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if err := dec.Decode(&rules); err != nil {
		return nil, fmt.Errorf("validation rules JSON: %w", err)
	}
	if rules == nil || len(rules) == 0 {
		return nil, fmt.Errorf("validation rules must be a nonempty object")
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		return nil, fmt.Errorf("trailing JSON after rules")
	} else if err != io.EOF {
		return nil, err
	}
	return rules, nil
}

func isNumeric(t string) bool {
	return strings.HasPrefix(t, "int") || strings.HasPrefix(t, "uint") || strings.HasPrefix(t, "float")
}
func boundLiteral(value *json.Number, typ string) (string, error) {
	if value == nil {
		return "", nil
	}
	n := value.String()
	if strings.HasPrefix(typ, "float") {
		bits := 64
		if typ == "float32" {
			bits = 32
		}
		if _, err := strconv.ParseFloat(n, bits); err != nil {
			return "", err
		}
		return n, nil
	}
	if strings.HasPrefix(typ, "uint") {
		bits := 64
		if typ != "uint" {
			v, err := strconv.Atoi(strings.TrimPrefix(typ, "uint"))
			if err != nil {
				return "", err
			}
			bits = v
		}
		num, err := strconv.ParseUint(n, 10, bits)
		if err != nil {
			return "", err
		}
		return strconv.FormatUint(num, 10), nil
	}
	bits := 64
	if typ != "int" {
		v, err := strconv.Atoi(strings.TrimPrefix(typ, "int"))
		if err != nil {
			return "", err
		}
		bits = v
	}
	num, err := strconv.ParseInt(n, 10, bits)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(num, 10), nil
}
func checkRule(typ string, r ValidationRule) error {
	if r.RequiredOnCreate && r.Nullable {
		return fmt.Errorf("required_on_create conflicts with nullable")
	}
	if r.MinLength != nil || r.MaxLength != nil || r.Format != "" {
		if typ != "string" {
			return fmt.Errorf("length and format rules require string")
		}
	}
	if r.MinLength != nil && *r.MinLength < 0 || r.MaxLength != nil && *r.MaxLength < 0 {
		return fmt.Errorf("length must be nonnegative")
	}
	if r.MinLength != nil && r.MaxLength != nil && *r.MinLength > *r.MaxLength {
		return fmt.Errorf("min_length exceeds max_length")
	}
	if r.Format != "" && r.Format != "email" {
		return fmt.Errorf("unsupported format %q", r.Format)
	}
	if r.Min != nil || r.Max != nil {
		if !isNumeric(typ) {
			return fmt.Errorf("numeric rules require numeric field")
		}
		min, err := boundLiteral(r.Min, typ)
		if err != nil {
			return err
		}
		max, err := boundLiteral(r.Max, typ)
		if err != nil {
			return err
		}
		if r.Min != nil && r.Max != nil {
			// Compare config literals only; generated comparisons retain exact integer precision.
			a, okA := new(big.Float).SetPrec(256).SetString(min)
			b, okB := new(big.Float).SetPrec(256).SetString(max)
			if !okA || !okB {
				return fmt.Errorf("invalid numeric range")
			}
			if a.Cmp(b) > 0 {
				return fmt.Errorf("min exceeds max")
			}
		}
	}
	return nil
}
func writeFieldValidation(b *strings.Builder, model string, f validationField) {
	r := f.Rule
	name := fmt.Sprintf("in.%s", f.Name)
	errPrefix := fmt.Sprintf("errs=append(errs,%sValidationError{Field:%q,", model, f.JSON)
	fmt.Fprintf(b, "if !%s.IsSet(){\n", name)
	if r.RequiredOnCreate {
		fmt.Fprintf(b, "if create{%sRule:\"required\",Message:\"field required on create\"})}\n", errPrefix)
	}
	fmt.Fprintf(b, "}else if %s.IsNull(){\n", name)
	if !r.Nullable {
		fmt.Fprintf(b, "%sRule:\"null\",Message:\"null not allowed\"})\n", errPrefix)
	}
	if r.RequiredOnCreate { /* nullable+required is rejected; null check already covers it */
	}
	fmt.Fprintf(b, "}else{\nv,_:=%s.Value()\n", name)
	if r.RequiredOnCreate && f.Type == "string" {
		fmt.Fprintf(b, "if create && strings.TrimSpace(v)==\"\"{%sRule:\"required\",Message:\"non-blank value required\"})}\n", errPrefix)
	}
	if r.MinLength != nil {
		fmt.Fprintf(b, "if utf8.RuneCountInString(v)<%d{%sRule:\"min_length\",Message:\"too short\"})}\n", *r.MinLength, errPrefix)
	}
	if r.MaxLength != nil {
		fmt.Fprintf(b, "if utf8.RuneCountInString(v)>%d{%sRule:\"max_length\",Message:\"too long\"})}\n", *r.MaxLength, errPrefix)
	}
	if r.Min != nil {
		n, _ := boundLiteral(r.Min, f.Type)
		fmt.Fprintf(b, "if v < %s{%sRule:\"min\",Message:\"below minimum\"})}\n", n, errPrefix)
	}
	if r.Max != nil {
		n, _ := boundLiteral(r.Max, f.Type)
		fmt.Fprintf(b, "if v > %s{%sRule:\"max\",Message:\"above maximum\"})}\n", n, errPrefix)
	}
	if r.Format == "email" {
		fmt.Fprintf(b, "addr,err:=mail.ParseAddress(v)\nif err!=nil || addr.Address!=v{%sRule:\"email\",Message:\"invalid email\"})}\n", errPrefix)
	}
	if !r.RequiredOnCreate || f.Type != "string" {
		// When no concrete value rule uses v, prevent an unused variable in generated Go.
		if r.MinLength == nil && r.MaxLength == nil && r.Min == nil && r.Max == nil && r.Format == "" {
			b.WriteString("_ = v\n")
		}
	}
	b.WriteString("}\n")
}
