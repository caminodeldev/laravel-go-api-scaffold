# MVP-01A — Relaciones ORM y soft delete explícito

Estado: **primera integración del generador offline**. No implica cierre de todo MVP-01 ni publicación de una API.

## Qué agrega

- El comando offline `scaffold-modelgen` conserva sus opciones actuales y acepta `-catalog catalog.json` (array de metadatos JSON emitidos por `scaffold-inspect` para las tablas implicadas).
- Deriva `has_one` desde una FK individual con constraint UNIQUE o PK **sobre esa misma columna**; en otro caso, usa `has_many`.
- Reconoce `belongs_to_many` solo para tabla puente con **exactamente dos FK individuales, dos columnas y PK/UNIQUE compuesta sobre ambas**. No inventa pivots con columnas adicionales ni supuestos ambiguos.
- Campos de relación generados `json:"-"` por defecto: no publican datos relacionados accidentalmente. La exposición externa corresponde a DTOs/Resources.
- `-soft-delete` exige una columna `deleted_at` nullable con tipo PostgreSQL `timestamp`/`timestamptz` y genera funciones opt-in `Active<Model>`, `SoftDelete<Model>` y `Restore<Model>` mediante `model.Query` / `model.Update`, **nunca `model.Delete`**.
- Nombres duplicados, metadatos contradictorios y tablas objetivo ausentes del catálogo fallan sin generar salida.

## Importante: límites de soft delete

En Laravel Go `go.laravel.com v0.2.0`, **no se ha acreditado un scope global nativo de soft delete**. En consecuencia:

1. La presencia de `DeletedAt *time.Time` NO filtra filas eliminadas automáticamente.
2. `Active<Model>()` es una consulta explícita y debe ser elegida por los handlers/servicios.
3. Las relaciones y consultas ORM generales tampoco reciben automáticamente un scope `deleted_at IS NULL`.
4. **No conectar estas operaciones a rutas públicas**, ni sustituir `model.Delete` por helpers sin verificar autorización, invariantes de dominio y filtrado de lecturas en la aplicación.
5. No hay migraciones, triggers, escrituras a PostgreSQL ni cambios a SIIP.

## Uso en el generador offline

```bash
# JSON previamente inspeccionado para la tabla actual y tablas relacionadas:
go run ./cmd/scaffold-modelgen -input ./metadata/core_users.json -catalog ./metadata/catalog.json

# Explicitamente para tablas que poseen deleted_at nullable timestamp:
go run ./cmd/scaffold-modelgen -input ./metadata/core_users.json -catalog ./metadata/catalog.json -soft-delete
```

El host `scaffold:model` y la generación directa desde el catálogo SQL se integrarán tras QA específico; el comando del host existente **no cambia en MVP-01A**. Un catálogo incompleto puede omitir relaciones inversas, pero no introduce FKs artificiales.

## QA de cierre de MVP-01A

- Pruebas unitarias con fixtures de `has_one`, `has_many`, `belongs_to_many`, detección conservadora de pivots, esquemas contradictorios y soft delete nullable.
- `go test ./...`, `go build ./...`, generación CLI y compilación de modelos en scratch contra la dependencia real (si el laboratorio dispone de `go.mod`/`go.sum`).
- `--check`: repositorio intacto. `--apply`: confirmación `SI`, commit local, sin push.
