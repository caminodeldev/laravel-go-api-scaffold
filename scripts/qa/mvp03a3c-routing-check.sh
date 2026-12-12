#!/usr/bin/env bash
set -euo pipefail
MODE="${1:---check}"
[[ "$MODE" == '--check' ]] || { echo '[BLOCK] Esta versión solo admite --check'; exit 2; }
BASE="$(git --no-pager rev-parse --short HEAD)"
LAB="${SIIP_LARAVEL_LAB:-$HOME/Proyectos/siip.woosoluciones.com/core-laravel}"
fail(){ echo "[BLOCK] $*" >&2; exit 1; }
echo '=== MVP-03A3C | ROUTING REAL v1 | --check ==='
[[ -f go.mod && -f internal/apigen/laravel_http_adapter.go ]] || fail 'Ejecutar desde raíz del scaffold'
[[ -n "$BASE" ]] || fail 'Sin baseline Git'
[[ -z "$(git --no-pager status --porcelain)" ]] || fail 'Git no limpio'
[[ -f "$LAB/go.mod" && -f "$LAB/go.sum" ]] || fail 'Laboratorio Laravel Go no disponible'
TMP="$(mktemp -d "${TMPDIR:-/tmp}/mvp03a3c.XXXXXXXX")"
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/repo" "$TMP/runtime/handlers" "$TMP/runtime/mutations"
# Copia de trabajo sin tocar el repositorio ni archivos ignorados.
git archive HEAD | tar -x -C "$TMP/repo"
cat > "$TMP/repo/internal/apigen/mvp03a3c_export_test.go" <<'GO'
package apigen
import (
 "os"
 "testing"
)
func TestMVP03A3CExport(t *testing.T) {
 for _, entry := range []struct{name string; generate func([]byte,string,[]string)([]byte,error)}{
  {"controller.go",GenerateHTTPMutationController},
  {"adapter.go",GenerateLaravelHTTPMutationAdapter},
 } {
  src,err:=entry.generate([]byte(mutationFixture),"example.com/app",[]string{"name"})
  if err!=nil {t.Fatal(err)}
  if err=os.WriteFile(os.Getenv("MVP03A3C_OUT")+"/"+entry.name,src,0600);err!=nil {t.Fatal(err)}
 }
}
GO
(cd "$TMP/repo" && MVP03A3C_OUT="$TMP/runtime/handlers" go test ./internal/apigen -run '^TestMVP03A3CExport$' -count=1) || fail 'No se pudo generar controlador y adaptador reales'
echo '[PASS] Controlador y adaptador generados desde fixture real'
cp "$LAB/go.mod" "$TMP/runtime/go.mod"
# El generador exige un module path cualificado; alinear el módulo aislado.
python3 - "$TMP/runtime/go.mod" <<'PYMOD'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
assert s.startswith("module app\n"), "unexpected Laravel lab module"
p.write_text(s.replace("module app\n", "module example.com/app\n", 1))
PYMOD
cp "$LAB/go.sum" "$TMP/runtime/go.sum"
cat > "$TMP/runtime/mutations/stub.go" <<'GO'
package mutations
import (
 "context"
 "errors"
 "encoding/json"
)
var ErrUnauthorized=errors.New("forbidden")
var ErrMalformedDTO=errors.New("malformed")
var ErrInvalidDTO=errors.New("invalid")
type RegionAuthorizer interface{}
type RegionStore interface{}
var Calls int
func CreateRegionValidated(_ context.Context,a RegionAuthorizer,s RegionStore,body []byte) error {return validate(a,s,body)}
func UpdateRegionValidated(_ context.Context,a RegionAuthorizer,s RegionStore,_ string,body []byte) error {return validate(a,s,body)}
func validate(a RegionAuthorizer,s RegionStore,body []byte)error{
 if a==nil||s==nil{return ErrUnauthorized}
 var m map[string]json.RawMessage
 if json.Unmarshal(body,&m)!=nil{return ErrMalformedDTO}
 if len(m)==0{return ErrInvalidDTO}
 if _,ok:=m["name"];!ok{return ErrInvalidDTO}
 Calls++
 return nil
}
GO
cat > "$TMP/runtime/handlers/routing_integration_test.go" <<'GO'
package handlers
import (
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "example.com/app/mutations"
 "go.laravel.com/routing"
 "go.laravel.com/web"
)
func TestGeneratedLaravelRouting(t *testing.T) {
 mutations.Calls=0
 adapter:=RegionLaravelHTTPAdapter{
  Controller:RegionMutationController{Authorizer:struct{}{},Store:struct{}{}},
  // TEST ONLY: this callback represents a trusted server-side auth decision.
  Authenticate:func(r *web.Request)bool{return r.Context().Value(labVerifiedKey{})==true},
 }
 router:=routing.New()
 router.Post("/regions",adapter.Post)
 router.Patch("/regions/{id}",adapter.Patch)
 handler,err:=router.Handler()
 if err!=nil{t.Fatalf("router handler: %v",err)}
 cases:=[]struct{name,method,path,body,ctype string;verified bool;want,calls int}{
  {"unauthenticated POST","POST","/regions",`{"name":"A"}`,"application/json",false,401,0},
  {"unauthenticated PATCH","PATCH","/regions/9",`{"name":"A"}`,"application/json",false,401,0},
  {"bad content type","POST","/regions",`{"name":"A"}`,"text/plain",true,400,0},
  {"empty body","POST","/regions","","application/json",true,400,0},
  {"malformed JSON","POST","/regions",`{`,"application/json",true,400,0},
  {"invalid DTO","POST","/regions",`{}`,"application/json",true,422,0},
  {"POST created","POST","/regions",`{"name":"A"}`,"application/json",true,201,1},
  {"PATCH no content","PATCH","/regions/9",`{"name":"B"}`,"application/json",true,204,2},
 }
 for _,tc:=range cases {t.Run(tc.name,func(t *testing.T){
  r:=httptest.NewRequest(tc.method,tc.path,strings.NewReader(tc.body))
  if tc.ctype!=""{r.Header.Set("Content-Type",tc.ctype)}
  if tc.verified{r=r.WithContext(context.WithValue(r.Context(),labVerifiedKey{},true))}
  response:=handler(web.NewRequest(r))
  if response==nil{t.Fatal("nil response")}
  if response.Status!=tc.want{t.Fatalf("status got %d want %d",response.Status,tc.want)}
  if mutations.Calls!=tc.calls{t.Fatalf("calls got %d want %d",mutations.Calls,tc.calls)}
 })}
}
type labVerifiedKey struct{}
func TestRoutingFailClosedWithoutCallback(t *testing.T){
 a:=RegionLaravelHTTPAdapter{Controller:RegionMutationController{Authorizer:struct{}{},Store:struct{}{}}}
 rt:=routing.New();rt.Post("/regions",a.Post)
 h,err:=rt.Handler();if err!=nil{t.Fatal(err)}
 r:=httptest.NewRequest(http.MethodPost,"/regions",strings.NewReader(`{"name":"A"}`))
 r.Header.Set("Content-Type","application/json")
 got:=h(web.NewRequest(r));if got==nil||got.Status!=401{t.Fatalf("expected 401, got %#v",got)}
}
GO
# Include context import for the server-side test-only identity marker.
python3 - "$TMP/runtime/handlers/routing_integration_test.go" <<'PYCTX'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();s=s.replace('import (\n "net/http"','import (\n "context"\n "net/http"',1);p.write_text(s)
PYCTX
# go.mod del laboratorio permanece intacto; solo cambia el módulo temporal.
(cd "$TMP/runtime" && GOWORK=off GOPROXY=off go test -count=1 -v ./handlers && GOWORK=off GOPROXY=off go vet ./handlers && GOWORK=off GOPROXY=off go build ./handlers) || fail 'Contrato HTTP generado no superó pruebas o compilación'
[[ -z "$(git --no-pager status --porcelain)" ]] || fail 'CHECK alteró Git'
echo '[PASS] Routing real: POST/PATCH despachados por routing.Router al adaptador generado; sin BD, Docker, SIIP, push ni commit'
echo '[INFO] Este gate valida routing.Router y handlers generados; NO valida ORM real ni Kernel completo.'
