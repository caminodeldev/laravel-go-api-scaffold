# Laravel Go API Scaffold

**Documentación:** [English](README.md) · **Español**

Herramientas para inspeccionar esquemas PostgreSQL y generar código Go que puedes integrar en una aplicación existente de [Laravel Go](https://go.laravel.com/). Incluye cuatro ejecutables y un paquete de integración con comandos Laravel Go. **No** instala automáticamente rutas, modelos, autenticación ni una API completa.

**Versión publicada:** `v0.1.1`. **Compatibilidad comprobada:** Go 1.27 y `go.laravel.com v0.2.0`.

## Requisitos

- Una aplicación Laravel Go existente, si vas a integrar el código generado.
- Go 1.27 o posterior y acceso a los módulos de Go.
- PostgreSQL para inspeccionar una base de datos real.
- Usuario de PostgreSQL con acceso mínimo y sesión de solo lectura.

## Instalación en un proyecto Laravel Go

Abre una terminal en la **raíz de tu aplicación Laravel Go** (donde está su `go.mod`). Hay dos formas de utilizar este proyecto.

### Opción A — Instalar los generadores como ejecutables (recomendado para empezar)

> **Nota de versión:** Los comandos `go install ...@v0.1.2` que aparecen a continuación corresponden a la próxima publicación. Solo funcionarán cuando se cree y publique el tag `v0.1.2`. Hasta entonces, compila las CLI localmente; `v0.1.1` sigue siendo la última versión publicada.

```bash
go install github.com/caminodeldev/laravel-go-api-scaffold/cmd/scaffold-inspect@v0.1.2
go install github.com/caminodeldev/laravel-go-api-scaffold/cmd/scaffold-modelgen@v0.1.2
go install github.com/caminodeldev/laravel-go-api-scaffold/cmd/scaffold-dtogen@v0.1.2
go install github.com/caminodeldev/laravel-go-api-scaffold/cmd/scaffold-apigen@v0.1.2
```

Go coloca los ejecutables en `$(go env GOPATH)/bin` (o `GOBIN`, si está definido). Añade ese directorio al `PATH` o invoca los binarios por su ruta. **Esta opción no modifica tu `go.mod` ni registra comandos dentro de Laravel Go.**

Comprueba la instalación:

```bash
"$(go env GOPATH)/bin/scaffold-inspect" -h
"$(go env GOPATH)/bin/scaffold-modelgen" -h
"$(go env GOPATH)/bin/scaffold-dtogen" -h
"$(go env GOPATH)/bin/scaffold-apigen" -h
```

Si has configurado `GOBIN`, reemplaza la ruta anterior por ese valor.

### Opción B — Agregar el módulo Go a tu aplicación

Si necesitas integrar los tipos `scaffold.InspectCommand` o `scaffold.ModelCommand` en el código fuente de Laravel Go:

```bash
# Desde la raíz de tu aplicación Laravel Go
go get github.com/caminodeldev/laravel-go-api-scaffold@v0.1.1
```

Luego puedes importar:

```go
import "github.com/caminodeldev/laravel-go-api-scaffold/scaffold"
```

**Importante:** `go get` agrega una dependencia a tu aplicación, pero **no registra automáticamente** comandos en su CLI. La conexión con el bootstrap o el mecanismo de registro de comandos de tu versión de Laravel Go debe hacerse explícitamente, después de revisar los tipos `InspectCommand` y `ModelCommand`. Tampoco genera ni activa rutas HTTP por sí solo.

## Primer uso: generar código a partir de PostgreSQL

Ejecuta estos comandos en un directorio de trabajo controlado; después mueve e integra los archivos generados en los paquetes adecuados de tu aplicación.

### 1. Inspeccionar una tabla

Prepara `DATABASE_URL` como variable de entorno **sin escribir credenciales en el repositorio ni en argumentos de consola**. La conexión debe tener `transaction_read_only=on` y permisos mínimos. Por ejemplo, comprueba este requisito con tu administrador de base de datos antes de ejecutar el inspector.

```bash
scaffold-inspect --table public.users > users.json
```

El comando devuelve metadatos del esquema, no filas de usuarios. Si la sesión no es de solo lectura, se niega a continuar.

### 2. Generar un modelo

```bash
scaffold-modelgen --input users.json > user_model.go
```

Opciones útiles: `--schema-prefix`, `--catalog <ruta-json>` para metadatos adicionales de relaciones y `--soft-delete` (solo si la tabla tiene `deleted_at` nullable compatible). `--input -` admite entrada estándar.

### 3. Generar un DTO de salida

```bash
scaffold-dtogen \
  --model-file user_model.go \
  --model User \
  --fields ID,Email \
  --package resources > user_resource.go
```

Los campos se incluyen mediante una lista explícita. `--rules <archivo-json>` permite habilitar reglas de validación para entradas de tres estados cuando corresponde.

### 4. Generar código de API

Sustituye `example.com/myapp` por el módulo real que figura en el `go.mod` de tu aplicación.

```bash
scaffold-apigen \
  --input users.json \
  --app-module example.com/myapp \
  --resource-handlers \
  --resource-fields id,email \
  --filter-fields email \
  --sort-fields id > user_handlers.go
```

El generador también dispone de modos opcionales y excluyentes: `--route-hint`, `--mutation-service`, `--orm-store`, `--validated-bridge`, `--http-mutations` y `--laravel-http-adapter`. Para escritura se exige una lista explícita `--write-fields`. Consulta todas las opciones con `scaffold-apigen -h`.

### 5. Integrar en Laravel Go

Revisa los archivos generados y adapta paquetes, imports y conexiones al proyecto de destino. Registra manualmente handlers y rutas; aplica la autenticación y autorización que corresponda; comprueba reglas de validación, transacciones, campos editables y migraciones. Los generadores imprimen código en salida estándar: **no despliegan, registran ni ejecutan automáticamente una API**.

## Límites conocidos de v0.1.1

- Generación de mutaciones y adaptador HTTP de Laravel Go es opcional y requiere revisión antes de usarse con datos reales.
- No se declara probado un flujo único HTTP → ORM → PostgreSQL de extremo a extremo dentro de la aplicación consumidora.
- Las tablas sin clave primaria simple admitida pueden no soportar todas las operaciones; las claves foráneas compuestas no se modelan como relaciones simples.
- Las ayudas de soft delete exigen `deleted_at` timestamp nullable y se habilitan explícitamente; **no** se garantiza que cualquier operación `Delete` sea borrado lógico sin revisar su implementación.
- No incluye generación automática de OpenAPI, idempotencia automática de escrituras ni suite completa de pruebas de la aplicación consumidora.

## Desarrollo y pruebas del repositorio

Si quieres desarrollar el propio scaffold:

```bash
git clone https://github.com/caminodeldev/laravel-go-api-scaffold.git
cd laravel-go-api-scaffold
go test -count=1 ./...
go vet ./...
go build ./...
```

La prueba de integración del inspector PostgreSQL es **opt-in** (`SIIP_RUN_PG_INSPECTOR_INTEGRATION=1`) y crea/elimina tablas en un laboratorio específico. **Nunca la actives contra producción**.

## Licencia

MIT. Ver [LICENSE](LICENSE).


## Próxima corrección (desarrollo local; sin publicar)

La versión publicada sigue siendo `v0.1.1` hasta crear un tag y publicarlo explícitamente.
La corrección **candidata a v0.1.2** desacopla las reglas de lectura GET y escritura, manteniendo `deleted_at` excluido:
`--resource-fields` utiliza nombres de columnas PostgreSQL (`id,name,created_at,updated_at`),
mientras `scaffold-dtogen --fields` utiliza nombres Go exportados (`ID,Name,CreatedAt,UpdatedAt`).
`created_at` y `updated_at` se pueden incluir en GET por allowlist explícita; `deleted_at` sigue excluido,
pero continúan prohibidos en escrituras genéricas. Contraseñas, secretos y tokens
se excluyen de las respuestas HTTP. No se crean rutas automáticamente.

Para probar cambios locales **antes de publicar una versión**, compila los CLI en este repositorio
con `go build -o /ruta/temporal/scaffold-apigen ./cmd/scaffold-apigen` y ejecuta
`go test -count=1 ./...`; **no** uses `go install ...@v0.1.2` hasta que exista el tag remoto.

### Módulos Go locales (candidata v0.1.2)

Se admite `--app-module app` cuando el proyecto declara `module app` en `go.mod`. Se aceptan módulos de un segmento, pero se siguen rechazando segmentos inseguros y recorridos de ruta. Este cambio corresponde a la futura `v0.1.2`; todavía no está disponible en el tag publicado `v0.1.1`.
