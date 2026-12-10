# GEN-02 — Generación de modelos Laravel Go ORM

Estado: validación funcional de lectura **PASS** (GEN-02E4D, diciembre de 2026). Baseline de implementación: `83b22d6`.

## Alcance

El paquete independiente `github.com/caminodeldev/laravel-go-api-scaffold` inspecciona esquemas PostgreSQL y genera estructuras Go para `go.laravel.com/model` (Laravel Go v0.2.0). El generador consume JSON del inspector y no necesita conectarse a PostgreSQL para producir código.

### Ejemplo de uso del generador

```bash
# Desde la raíz del repositorio, usando un JSON previamente obtenido con scaffold:inspect:
go run ./cmd/scaffold-modelgen -input ./inspector.json > ./modelo_generado.go
# Opcional: -schema-prefix, para prefijar nombres de modelos y relaciones.
```

La ruta `inspector.json` es ilustrativa: debe existir y contener el JSON del inspector. El archivo de salida es ilustrativo; revise el paquete, nombres de tipos y posibles referencias a otros modelos antes de incorporarlo a una aplicación.

## Contrato ORM

- **PK simple:** el campo Go de identidad se llama `ID` y conserva la columna física mediante `db:"nombre_columna"`. Ejemplo: `ID int64 \`json:"id_person" db:"id_person"\``.
- **PK `id` convencional:** `ID` con `db:"id"`.
- **Colisión:** si una PK simple distinta de `id` coexiste con una columna física `id`, esta última se representa mediante un nombre Go alternativo (`IDColumn`) para reservar `ID` a la PK real.
- **PK compuesta o tabla sin PK:** se conservan las columnas; **no** se sintetiza un `ID` ficticio. Estas estructuras no deben presentarse como compatibles con operaciones ORM que exigen un campo Go `ID`.
- **Relaciones:** las FK simples se representan como `belongs_to` con `foreign_key` y `owner_key` explícitos; las FK compuestas no se transforman automáticamente en una relación simple.
- **Esquemas:** `TableName()` conserva `schema.table`.
- **Seguridad JSON:** los campos de credenciales reconocidos conservan `json:"-"`; revise manualmente otros datos sensibles antes de exponer modelos por API.
- **Tipos:** solo se generan tipos PostgreSQL admitidos por el generador; tipos no soportados provocan error explícito.

## Ejemplo conceptual de consulta ORM

```go
// Estos tipos ilustran la interfaz del ORM; no son código generado literalmente.
type Region struct {
    ID int64 `json:"id" db:"id"`
}
func (Region) TableName() string { return "core.regions" }

type Commune struct {
    ID int64 `json:"id" db:"id"`
    IDRegion int64 `json:"id_region" db:"id_region"`
    Region *Region `json:"region,omitempty" model:"belongs_to,foreign_key=id_region,owner_key=id"`
}
func (Commune) TableName() string { return "core.communes" }

// Con ctx configurado por la conexión Laravel Go:
// region, err := model.Query[Region]().First(ctx)
// region, err := model.Find[Region](ctx, id)
// commune, err := model.Query[Commune]().With("region").First(ctx)
```

## Evidencia y límites del QA

- **GEN-02E1A:** reflexión y SQL generado para PK personalizada, tabla calificada y `belongs_to`.
- **GEN-02E1B1:** pruebas de contrato test-first detectaron brechas y guiaron corrección.
- **GEN-02E2/E3:** pruebas de regresión, compilación y commit local `83b22d6`.
- **GEN-02E4B/C:** catálogo y consultas SQL reales en base de laboratorio `siip_laravel`, con transacción de solo lectura.
- **GEN-02E4D:** `model.First[Region]`, `model.Find[Region]`, `model.With` (Commune → Region) y `model.Get[PersonProfile]` ejecutados satisfactoriamente en PostgreSQL. La tabla `core.person_profiles` tenía **0 filas**: la PK personalizada `id_person` se comprobó mediante modelo y SQL, **no** recuperando una fila real.
- No se ejecutaron `Create`, `Update` ni `Delete`; no se ha demostrado escritura ORM, soporte completo de claves compuestas ni funcionamiento de todas las tablas del esquema.
- El rol de aplicación del laboratorio tiene algunos privilegios de escritura; durante las pruebas se verificó `transaction_read_only=on`. Esto **no** convierte al rol en un usuario de solo lectura.

## Seguridad y separación de entornos

El repositorio de este paquete es independiente del proyecto SIIP. Las pruebas reales utilizaron exclusivamente `siip_laravel`; no se modificó `woo_siip`, no se ejecutaron migraciones, no se iniciaron servicios y no se hizo push. No registrar contraseñas ni cadenas de conexión en documentación o logs.

## Siguiente etapa: GEN-03

Definir el alcance del scaffold de API sobre modelos generados (rutas, controladores, validación, permisos, paginación y pruebas) **antes** de implementar; conservar la separación entre generación offline y pruebas contra el laboratorio. Priorizar compatibilidad explícita y evitar CRUD automático para modelos sin identidad ORM compatible.
