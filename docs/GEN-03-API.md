# GEN-03A/B — Contrato y primer generador de handlers REST

Estado: generador inicial **solo lectura**. No hay endpoints instalados automáticamente.

## Contrato

- Entrada: JSON del inspector `scaffold:inspect`, tabla PostgreSQL con **una PK simple** y columnas válidas.
- Salida: archivo Go `package handlers` con funciones `Index<Model>` (GET colección; máximo fijo 50 filas) y `Show<Model>` (GET por PK).
- ORM: `model.Query[models.<Model>]().ForPage(1,50).Get(r)` y `.Find(r,r.PathValue(...))`.
- Los modelos se generan por separado con `scaffold-modelgen`; se asume que están bajo `<app-module>/models`, con nomenclatura sin `-schema-prefix`.
- Tablas con PK compuesta, sin PK o PK nullable **se rechazan**. No existen acciones POST, PUT, PATCH ni DELETE.
- El generador **no registra rutas** ni modifica los proyectos de destino.

## Seguridad antes de integrar

**Nunca publicar los handlers sin middleware de autenticación y autorización por recurso**. El parámetro `protected` del ejemplo es el router ya protegido que aporta la aplicación. El ejemplo no agrega una política de permisos y no se debe tratar como autorización automática.

Los modelos conservan `json:"-"` para credenciales conocidas, pero eso **no** constituye un contrato seguro de exposición de datos: hay que revisar los demás campos personales/sensibles y preferir DTOs con allowlist antes de usar estos handlers con información real. Para datos policiales, no publicar estos handlers tal como están.

## Ejemplo offline

```bash
# inspector.json contiene metadatos JSON reales, obtenidos previamente.
go run ./cmd/scaffold-apigen -input inspector.json -app-module example.com/app > handlers_generated.go
go run ./cmd/scaffold-apigen -input inspector.json -route-hint
```

El ejemplo generado de rutas **no es ejecutable sin integrarlo a una aplicación**. Regístrelo solo dentro de un grupo con autenticación y autorización. Ajuste ubicación, nombre de paquete, modelo e import del proyecto de destino.

## Límites de QA

Los tests verifican sintaxis del código generado, operaciones GET, guardias de metadatos, determinismo y rechazo de rutas mutantes. Todavía **no** son pruebas HTTP funcionales ni compilación de los handlers generados dentro del laboratorio Laravel Go; GEN-03C–F cubrirá integración, protección, DTOs y API completa.
