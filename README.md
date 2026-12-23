# Clutch

Plataforma de torneos de esports amateur para Latinoamérica: inscripciones, check-in, brackets, reporte de resultados con disputas y webhooks firmados para que otros sitios (como LobbyCO) publiquen los resultados.

> En construcción, PR por PR. El diseño está en [docs/architecture.md](docs/architecture.md).

| Pieza | Lenguaje | Estado |
| --- | --- | --- |
| Motor de brackets (`services/engine`) | Rust | Librería lista: eliminación simple y doble, liga y tabla |
| API (`services/api`) | Go | Pendiente |
| Consola de organizadores (`apps/web`) | React + TypeScript | Pendiente |
| App de jugadores (`apps/mobile`) | Flutter | Pendiente |

## Documentación

- [Arquitectura](docs/architecture.md) y [decisiones (ADR)](docs/adr/)
- [Modelo de amenazas](docs/threat-model.md) y [política de seguridad](SECURITY.md)
- [Guía para agentes de IA](AGENTS.md)

Hecho por Luis Fernando Posada Cano.
