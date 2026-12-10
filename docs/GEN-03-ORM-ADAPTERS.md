# GEN-03E — Adaptadores ORM opt-in, sin publicación de rutas

Generar **dos archivos** para el mismo recurso con PK simple y allowlist idéntica:

```sh
go run ./cmd/scaffold-apigen -input inspector.json -mutation-service -write-fields=name > region_mutations.go
go run ./cmd/scaffold-apigen -input inspector.json -orm-store -write-fields=name -app-module=example.com/app > region_orm_store.go
```

Ambos archivos usan `package mutations`, pero son conceptualmente distintos: el primero **autoriza** cada operación usando un `Authorizer` de la aplicación; el segundo aporta persistencia Laravel Go (`model.Create`, `model.Update`, `model.Delete`) y nunca debe invocarse sin pasar por el primero. La aplicación debe suministrar `Authorize` con control por identidad, operación, recurso y unidad/tenant. No hay autenticación o autorización real instalada por el generador.

## Seguridad y límites

- `AllowCreate`, `AllowUpdate` y `AllowDelete` son **false** de forma predeterminada; `Validate` es **nil**. Sin una política explícita no se escribe.
- `-write-fields` es obligatorio; las columnas sensibles, de auditoría y PK se rechazan. Las asignaciones usan `db` tags y decodificación JSON al tipo Go; no aceptan nombres de campo arbitrarios.
- La función `Validate` debe hacer validación de dominio y estado, pertenencia al tenant, unicidad, concurrencia, reglas sobre columnas obligatorias y efectos secundarios. El generador no puede inferir esas reglas solo del catálogo SQL.
- `model.Create` inserta otros campos con sus valores cero según el ORM; **nunca habilitar Create** sin auditar las columnas obligatorias, valores por defecto y efectos de hooks.
- `Delete` es borrado del ORM y no garantiza soft-delete: **nunca habilitar Delete** sin revisar políticas, referencias y cascadas.
- Ningún adaptador se registra en rutas; los ejemplos GET existentes siguen siendo recomendaciones de registro manual, no protección real.
- GEN-03F debe compilar los archivos generados contra Laravel Go v0.2.0 en un módulo desechable y probar las rutas HTTP con adaptadores falsos. Sin eso, no se afirma que un CRUD HTTP completo funcione.

Este hito no ejecuta SQL, no escribe SIIP ni cambia el laboratorio.
