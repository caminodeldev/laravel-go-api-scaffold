# Changelog

## [v0.1.2] — Unreleased

- Fix generated GET resource projections: explicit read-field allowlists, including optional creation/update timestamps; exclude sensitive fields and `deleted_at`.
- Keep read and write field policies separate; generic writes do not accept managed timestamps.
- Support single-segment local Go application modules such as `module app` in API generators.
- Clarify standalone CLI installation, explicit Laravel Go integration, and application-owned route authentication/authorization.
- Validate generator output using an isolated Laravel Go v0.2.0 application with PostgreSQL read-only HTTP/ORM tests; validate scaffold with Go tests, build, and vet.

Release note: generated handlers are not automatically registered or secured. The consuming application must enforce authentication, authorization, and field policies before exposing routes.

## [v0.1.1] — Previously published

Previous release. Refer to Git history and the `v0.1.1` tag for its exact contents.
