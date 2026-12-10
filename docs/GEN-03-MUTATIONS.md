# GEN-03C+D — Contrato de mutaciones fail-closed

Se agrega un **servicio de mutaciones opt-in**, separado de los handlers GET existentes. No hay rutas POST/PUT/PATCH/DELETE, controladores HTTP mutantes ni adaptadores de base de datos instalados automáticamente.

## Generar un servicio

```bash
go run ./cmd/scaffold-apigen -input inspector.json \
  -mutation-service -write-fields=name > region_mutations.go
```

El comando requiere una tabla con PK simple y una **allowlist explícita** de columnas existentes. Rechaza la PK, duplicados, credenciales conocidas y campos de auditoría (`created_at`, `updated_at`, `deleted_at`). No se hace inferencia de campos escribibles a partir de una tabla.

## Contrato de integración

El código generado expone `Create<Model>`, `Update<Model>` y `Delete<Model>` como **funciones de servicio**, no endpoints HTTP. Exige dos implementaciones proporcionadas por la aplicación: `Authorizer`, que debe resolver identidad, recurso, operación y permisos; y `Store`, que debe aplicar validación de dominio y persistencia mediante ORM. Ante autorización o adaptadores ausentes, falla cerrado. Los campos ajenos a la allowlist y los cuerpos JSON vacíos o nulos se rechazan.

**Ninguna función generada es segura para publicarse directamente**: las implementaciones de `Store` deben validar tipos, límites, reglas de negocio, pertenencia de unidad, transacciones, efectos en cascada y conflictos de concurrencia antes de escribir. La aplicación debe proporcionar rate limiting, autenticación y autorización real; la interfaz por sí sola no concede permisos.

## Fuera de alcance en este hito

- No se modifican conexiones ni registros PostgreSQL.
- No se generan rutas HTTP mutantes ni controladores para estas operaciones.
- No se implementan adaptadores ORM de escritura; no se realizan pruebas `Create`/`Update`/`Delete` contra base real.
- No existe política universal de borrado físico o lógico: corresponde al recurso y debe definirse antes de integrar `Delete`.

El siguiente hito debe cerrar validación de tipos y adapters, luego registrar rutas protegidas con pruebas HTTP integrales en un entorno desechable.
