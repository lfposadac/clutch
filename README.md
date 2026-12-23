# Clutch

Plataforma de torneos de esports amateur para Latinoamérica: inscripciones, check-in, brackets, reporte de resultados con disputas y webhooks firmados para que otros sitios (como LobbyCO) publiquen los resultados.

> En construcción, PR por PR. El diseño está en [docs/architecture.md](docs/architecture.md).

| Pieza | Lenguaje | Estado |
| --- | --- | --- |
| Motor de brackets (`services/engine`) | Rust | Listo: librería y servicio HTTP con Swagger UI en `/docs` |
| API (`services/api`) | Go | Esqueleto: salud, contrato OpenAPI, Swagger UI en `/docs`, migraciones |
| Consola de organizadores (`apps/web`) | React + TypeScript | Pendiente |
| App de jugadores (`apps/mobile`) | Flutter | Pendiente |

## Probar el motor

```bash
cd services/engine
cargo test                      # incluye torneos simulados al azar
cargo run -p engine-http        # http://localhost:8081/docs
```

## Todo junto

```bash
docker compose up --build   # API en http://localhost:8080/docs
```

## Documentación

- [Arquitectura](docs/architecture.md) y [decisiones (ADR)](docs/adr/)
- [Modelo de amenazas](docs/threat-model.md) y [política de seguridad](SECURITY.md)
- [Guía para agentes de IA](AGENTS.md)

Hecho por Luis Fernando Posada Cano.
