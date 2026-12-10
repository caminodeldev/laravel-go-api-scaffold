# GEN-03F — Integración real y pruebas HTTP aisladas

## Estado: PASS (ejecución local con dependencias cacheadas)

- Baseline `731f3f0` en `master`.
- Se genera **modelo**, **handlers GET**, **servicio de mutaciones**, **adaptador ORM** desde el mismo fixture PostgreSQL de `core.regions` (PK simple).
- Se compilan los cuatro productos juntos en un módulo **temporal**, utilizando una copia de `go.mod` y `go.sum` del laboratorio Laravel Go; sin tocar dicho laboratorio.
- Pruebas `net/http/httptest` (harness de prueba, **no** router Laravel Go) ejercitan autorización nula, denegación, campos protegidos y llamadas autorizadas a un store falso. Ninguna prueba ejecuta SQL.
- Se verifica que `RegionORMStore{}` deniega `Create`, `Update`, `Delete` antes de cualquier acceso DB.
- Todos los comandos Go se ejecutan con `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly`.

## Lo que NO valida

- No instala ni prueba rutas Laravel Go reales, middleware de autenticación/RBAC, filtros tenant, validación de dominio ni respuestas serializadas de un handler real.
- No prueba llamadas ORM reales contra PostgreSQL ni semántica de `soft-delete`, concurrencia, hook o transacción.
- El harness responde `403` tanto a payload inválido como a denegación: **no es contrato definitivo de estados HTTP**.
- No habilita CRUD público ni la escritura en SIIP. Registrar rutas requiere autorización explícita por recurso y pruebas end-to-end adicionales.

## Gate siguiente

GEN-03G: decidir si cerrar GEN-03 como **scaffold de servicios sin routes automáticas** o ampliar a rutas Laravel Go protegidas y QA HTTP en framework antes del MVP.
