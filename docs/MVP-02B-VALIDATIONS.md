# MVP-02B — Validaciones declarativas y PATCH tri-state

## Objetivo y decisión de compatibilidad

`scaffold-dtogen -rules reglas.json` activa un modo nuevo **opt-in**. Sin `-rules`, el comando mantiene el comportamiento de MVP-02A (Input con punteros). El Resource continúa limitado a los campos seleccionados con `-fields`.

## Ejemplo

```bash
# Modelo Go: /ruta/models/user.go, con campos Name, Email, Age, Nickname
cat > /tmp/user.rules.json <<'JSON'
{
  "name": {"required_on_create": true, "min_length": 2, "max_length": 80},
  "email": {"required_on_create": true, "format": "email"},
  "age": {"min": 0, "max": 120},
  "nickname": {"nullable": true, "max_length": 50}
}
JSON

go run ./cmd/scaffold-dtogen \
  -model-file /ruta/models/user.go \
  -model User \
  -fields ID,Name,Email,Age,Nickname,CreatedAt \
  -rules /tmp/user.rules.json \
  > /tmp/user_resource.go
```

El campo `ID` y los timestamps administrados pueden aparecer en el Resource, pero **nunca** en el Input de escritura. Relaciones y campos sensibles quedan excluidos o bloqueados. La seguridad utiliza el nombre Go y el nombre JSON para evitar alias engañosos.

## Contrato de entradas

El modo validado genera un tipo `UserPatchField[T]` que distingue de forma explícita:

| JSON | `IsSet()` | `IsNull()` | `Value()` |
| --- | --- | --- | --- |
| `{}` | false | false | (_, false) |
| `{"nickname":null}` | true | true | (_, false) |
| `{"nickname":""}` | true | false | ("", true) |
| `{"age":0}` | true | false | (0, true) |

`UnmarshalJSON` exige objeto JSON, rechaza claves desconocidas, duplicadas y variantes de mayúsculas/minúsculas, y rechaza tipos incompatibles. Los errores de validación se expresan como `{field,rule,message}` mediante `ValidateCreate()` y `ValidatePatch()`.

## Reglas

- `required_on_create`: exige el campo para creación; para strings también rechaza una cadena vacía o solo espacios. No exige campos en `PATCH`.
- `nullable`: permite `null` explícito (por defecto se rechaza). No es compatible con `required_on_create`.
- `min_length` / `max_length`: longitud en puntos de código Unicode, solo strings.
- `min` / `max`: límites numéricos para tipos Go numéricos compatibles.
- `format: "email"`: validación sintáctica basada en `net/mail`, sin verificar la existencia del buzón.

Las reglas se aplican a **nombres JSON de campos editables**. Se rechazan reglas desconocidas, contradictorias o incompatibles con el tipo. Las propiedades de reglas desconocidas también se rechazan.

## Límites de seguridad

Esta fase **no** aplica valores a modelos, **no** autoriza operaciones, **no** realiza escrituras ni define semántica HTTP. El consumidor debe llamar a `ValidateCreate()` o `ValidatePatch()` y rechazar errores **antes** de persistir; además debe aplicar reglas de autorización por campo y entidad. `null` permitido por la regla no implica que la columna admita NULL en PostgreSQL. No se afirma soporte de scopes globales, validaciones de negocio, regex ni OpenAPI en esta fase.

No se modifican las bases de datos, Laravel Go ni Docker. QA incluye tests de generación y ejecución de código Go generado en un módulo temporal independiente.
