# Clutch

Plataforma de torneos de esports amateur para Latinoamérica: inscripciones, check-in, brackets, reporte de resultados con disputas y webhooks firmados para que otros sitios (como LobbyCO) publiquen los resultados.

> En construcción, PR por PR. El diseño está en [docs/architecture.md](docs/architecture.md).

**Demos** (la cuenta ya viene escrita; datos ficticios y una API que corre en tu navegador):

- Consola de organizadores: <https://lfposadac.github.io/clutch/>. Los brackets y las tablas los calcula el motor de Rust compilado a WebAssembly. Puedes arrancar el torneo de Rocket League, fijar resultados y resolver la disputa de la Copa Valorant.
- App de jugadores (Flutter web): <https://lfposadac.github.io/clutch/app/>. Reporta tu semifinal de la Copa Valorant, haz check-in en Rocket League o inscríbete en Street Fighter 6.

<table>
  <tr>
    <td><img src="docs/img/torneos.png" alt="Torneos de una organización, cada uno con el color y la sigla de su juego"></td>
    <td><img src="docs/img/bracket.png" alt="Bracket de doble eliminación terminado, con el campeón"></td>
  </tr>
</table>

| Pieza | Lenguaje | Estado |
| --- | --- | --- |
| Motor de brackets (`services/engine`) | Rust | Listo: librería y servicio HTTP con Swagger UI en `/docs` |
| API (`services/api`) | Go | Cuentas, organizaciones con roles, torneos, inscripciones con check-in, brackets, reporte de resultados, disputas y webhooks firmados; Swagger UI en `/docs` |
| Consola de organizadores (`apps/web`) | React + TypeScript | Organizaciones, torneos, inscritos, arranque, bracket en vivo, disputas, liga y webhooks; tipos generados desde el contrato |
| App de jugadores (`apps/mobile`) | Flutter | Cuenta y sesión segura, torneos con inscripción y check-in, partidas con reporte de resultado y tabla de la liga |

## Probar el motor

```bash
cd services/engine
cargo test                      # incluye torneos simulados al azar
cargo run -p engine-http        # http://localhost:8081/docs
```

## Probar la API

Necesita PostgreSQL; las pruebas de partidas corren contra el motor real.

```bash
cd services/engine && PORT=8091 cargo run -p engine-http &
cd services/api
export TEST_DATABASE_URL=postgres://clutch:clutch@localhost:5432/clutch_test?sslmode=disable
export TEST_ENGINE_URL=http://127.0.0.1:8091   # sin ella se omiten las pruebas de partidas
go test -race ./...
```

## Todo junto

```bash
docker compose up --build   # API en http://localhost:8080/docs
```

## Documentación

- [Arquitectura](docs/architecture.md) y [decisiones (ADR)](docs/adr/)
- [Consola web: sesión, CSP e idiomas](docs/web.md)
- [App de jugadores: sesión, contrato y red](docs/mobile.md)
- [Webhooks: eventos y cómo verificar la firma](docs/webhooks.md)
- [Modelo de amenazas](docs/threat-model.md) y [política de seguridad](SECURITY.md)

Hecho por Luis Fernando Posada Cano.
