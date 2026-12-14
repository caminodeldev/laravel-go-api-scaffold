# Laravel Go API Scaffold — v0.1.2 DRAFT / BORRADOR

**Status / Estado:** local, unreleased / local, sin publicar. No remote tag, GitHub release, or push.

## English
- Fixed GET resource projection: `created_at`/`updated_at` can be explicitly read; `deleted_at` stays forbidden for GET/filter/sort.
- Generic write protection remains intact; credentials, tokens, and secrets remain blocked from GET.
- Added regression tests for GET timestamps, sensitive-field rejection, and managed-write safeguards.
- Clarified separate Go-field and PostgreSQL-field CLI allowlists in both READMEs.
- No automatic routes, authentication, or end-to-end application integration are claimed.

## Español
- Corregida la proyección GET: permite lectura explícita de `created_at` y `updated_at`, pero mantiene `deleted_at` excluido de GET/filtros/ordenamiento.
- Se conservan restricciones de escritura de campos administrados y exclusión de secretos en GET.
- Agregadas pruebas de regresión y aclarados ejemplos de ambos comandos y versiones.
- No se considera validada la integración HTTP → ORM → PostgreSQL en la aplicación consumidora.

## Usage / Uso
```bash
scaffold-dtogen --model-file user_model.go --model User --fields ID,Name,CreatedAt,UpdatedAt --package resources
scaffold-apigen --input users.json --app-module example.com/myapp --resource-handlers --resource-fields id,name,created_at,updated_at
```

**Release gate / Publicación:** full QA and consuming-app integration review, then explicit decision on tag/push/release.

## Installation references / Referencias de instalación
- Both READMEs now show `go install ...@v0.1.2` **for the next release only**.
- These commands are not usable until the tag is created and published.
- Los README muestran `v0.1.2` como versión futura; no es una versión publicada.

- Fix: accept single-segment Go application modules (for example `module app` / `--app-module app`) in API, ORM and Laravel adapters while retaining unsafe-path rejection.
- Corrección: admitir módulos Go de un segmento (`module app` / `--app-module app`) sin relajar la validación de rutas inseguras.
- Regression coverage: valid local modules and rejected traversal, whitespace, quotes and empty segments.
