# Checkpoint maestro — GEN-03 (API scaffold Laravel Go)

**Cierre:** GEN-03G. **Proyecto:** `github.com/caminodeldev/laravel-go-api-scaffold`.
**Baseline de cierre previo:** `4b68a08`, rama `master`. Sin push remoto.

## Propósito y arquitectura

El generador inspecciona metadatos PostgreSQL (GEN-01), produce modelos compatibles con el ORM Laravel Go (GEN-02) y genera componentes de API (GEN-03). La generación de código **no** equivale a publicar endpoints ni habilitar escrituras. SIIP y sus bases no son destino de cambios en este ciclo.

## Hitos y evidencia

| Hito | Estado | Evidencia / límite |
|---|---|---|
| GEN-01 | PASS | Inspector PostgreSQL. |
| GEN-02 | PASS | Modelos, PK personalizada y relaciones; integración ORM real de lectura. |
| GEN-03A+B | PASS | Handlers `Index` y `Show`, CLI `scaffold-apigen`; no rutas registradas. |
| GEN-03C+D | PASS | Contratos de mutación con autorización obligatoria y campos permitidos explícitos. |
| GEN-03E | PASS | Adaptadores ORM opt-in; escrituras denegadas por defecto. |
| GEN-03F | PASS | Compilación real de cuatro salidas contra dependencias Laravel Go del laboratorio; pruebas HTTP contractuales en memoria. |
| GEN-03G | PASS condicionado | Cierre documental tras QA Go y commit local. |

## Comandos y archivos

- `cmd/scaffold-inspect`: inspección de esquema.
- `cmd/scaffold-modelgen`: generación de modelos.
- `cmd/scaffold-apigen`: generación de handlers y componentes opcionales de mutación.
- `internal/apigen/generator.go`: handlers GET.
- `internal/apigen/mutations.go`: contratos de mutación.
- `internal/apigen/orm_store.go`: adaptadores ORM opt-in.
- Consultar `docs/GEN-02-ORM.md`, `docs/GEN-03-API.md`, `docs/GEN-03-MUTATIONS.md`, `docs/GEN-03-ORM-ADAPTERS.md` y `docs/GEN-03-INTEGRATION-QA.md` para sintaxis y restricciones vigentes. **No inferir flags ni rutas de este resumen**.

## Seguridad y restricciones

1. Sin política explícita de autorización, toda mutación se deniega.
2. Sin lista explícita de columnas permitidas, no se habilita escritura.
3. Tablas sin PK simple apta no reciben operaciones mutantes automáticas.
4. No se registran rutas automáticamente. Ningún handler mutante queda publicado por GEN-03.
5. Los DTO y la validación de dominio deben impedir exposición de datos sensibles, más allá de `json:"-"`.
6. No se probaron Create/Update/Delete reales contra PostgreSQL ni endpoints del router Laravel Go.
7. Las pruebas HTTP de GEN-03F utilizaron `httptest`/almacén falso; **no** el router real.
8. GEN-03F no modificó SIIP, PostgreSQL ni Docker; no hubo push.

## QA y evidencia de GEN-03F

- `go test ./...` del generador: PASS.
- Compilación de modelos, handlers, contratos y adaptadores contra dependencias Laravel Go: PASS.
- `TestContractHTTPFailClosed`: PASS.
- `TestORMStoreNeverWritesByDefault`: PASS.
- Commit de integración: `4b68a08` (`🧪 test: valida integración real y contrato HTTP aislado GEN-03F`).
- Un bloqueo inicial de GEN-03F v1 se corrigió en v2: comprobación demasiado rígida de `go.mod`; no era un error ORM demostrado.

## Riesgos abiertos / condiciones para GEN-04

- Validar firmas y comportamiento del router real Laravel Go y su middleware.
- Implementar autenticación, autorización por recurso/acción y filtros de acceso a filas.
- DTOs con allowlist de respuesta, validación de entrada y tratamiento de errores HTTP.
- Semántica DELETE (soft/hard) definida por recurso, no supuesta.
- Pruebas HTTP de extremo a extremo, incluyendo denegación y casos negativos.
- Probar persistencia solo en un entorno aislado expresamente autorizado; nunca sobre `woo_siip` ni bases de SIIP existentes.
- No realizar push antes de la decisión de publicación del MVP.

## Próximo roadmap — GEN-04

| Hito | Entregable | Gate |
|---|---|---|
| GEN-04A | Contrato de rutas Laravel Go, DTOs y política auth | Compilación y pruebas negativas |
| GEN-04B | Router GET funcional con datos falsos | HTTP real aislado |
| GEN-04C | Mutaciones opt-in con autorización efectiva | Sin bypass ni mass assignment |
| GEN-04D | Pruebas E2E con DB de prueba aislada, si se autoriza | Sin cambios SIIP |
| GEN-04E | QA, documentación y checkpoint | Commit local limpio |

## Trazabilidad Git

La tabla siguiente se obtiene del repositorio local durante la ejecución de GEN-03G; no se reconstruye manualmente.

| Commit | Descripción |
|---|---|
| `a0be675` | ✨ feat: genera modelos Go desde esquemas PostgreSQL |
| `cbd2ace` | ✨ feat: incorpora claves y relaciones belongs_to al generador |
| `314355b` | ✨ feat: incorpora comando scaffold:model para Laravel Go |
| `8f00202` | 🔒 feat: protege campos sensibles en modelos generados |
| `f08695c` | ✨ feat: mejora nomenclatura y prefijos de esquema en modelos |
| `4675146` | 🔒 fix: asegura escritura y publicación de modelos generados |
| `83b22d6` | ✨ feat: integra claves primarias ORM y pruebas de regresión |
| `99d9d47` | 📝 docs: cierra integración ORM y documenta contrato GEN-02 |
| `7393c11` | ✨ feat: genera handlers REST de lectura con contrato seguro |
| `6cf5b08` | ✨ feat: genera contratos de mutación con autorización explícita |
| `731f3f0` | ✨ feat: genera adaptadores ORM opt-in con escritura denegada por defecto |
| `4b68a08` | 🧪 test: valida integración real y contrato HTTP aislado GEN-03F |
