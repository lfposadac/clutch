# Arquitectura

Clutch organiza torneos de esports amateur: una organización publica un torneo, los jugadores se inscriben y hacen check-in, el motor arma el bracket, los jugadores reportan resultados (si no coinciden, hay disputa y decide la organización) y cada cambio importante sale como webhook firmado hacia quien se suscriba, por ejemplo LobbyCO.

## Componentes

```mermaid
flowchart LR
  W[Web de organizadores<br/>React + TypeScript] -->|HTTPS + JWT| A
  M[App de jugadores<br/>Flutter: Android, iOS, web] -->|HTTPS + JWT| A
  subgraph A[API · Go]
    direction TB
    H[adaptador HTTP] --> APP[casos de uso]
    APP --> D[dominio]
    APP --> PG[(PostgreSQL)]
    APP --> OB[outbox]
  end
  APP -->|HTTP + JSON| E[Motor de brackets · Rust]
  OB --> WH[repartidor de webhooks] -->|HMAC-SHA256| L[LobbyCO y otros suscriptores]
```

| Componente | Lenguaje | Responsabilidad | Despliegue gratuito previsto |
| --- | --- | --- | --- |
| `services/engine` | Rust | Funciones puras: generar brackets (eliminación simple y doble, todos contra todos) y calcular tablas. Sin estado ni base de datos | Contenedor (Koyeb) y Cloudflare Workers (WASM) |
| `services/api` | Go | Cuentas, organizaciones, torneos, inscripciones, check-in, partidas, disputas, webhooks. Única dueña de la base de datos | Koyeb + PostgreSQL en Neon |
| `apps/web` | React | Consola de organizadores: crear torneos, arrancarlos, ver el bracket, resolver disputas, configurar webhooks | Cloudflare Pages |
| `apps/mobile` | Flutter | App de jugadores: buscar torneos, inscribirse, check-in, ver sus partidas y reportar resultados | Android/iOS por artefactos de CI y versión web |

## Decisiones

- **Microservicios, pero solo dos.** El motor de brackets es lógica pura, intensiva en reglas y fácil de probar con propiedades; vive aparte en Rust, sin estado. Todo lo que tiene datos y permisos vive en la API de Go. Ver [ADR 0001](adr/0001-api-go-y-motor-rust.md).
- **El motor genera, la API juega.** El motor arma el bracket una vez al arrancar; el avance de cada partida lo hace el dominio de la API en una transacción. Los dos jugadores reportan y la organización decide las disputas. Ver [ADR 0003](adr/0003-reporte-de-resultados.md).
- **Arquitectura hexagonal en la API**: el dominio no conoce HTTP ni SQL; los adaptadores (HTTP, PostgreSQL, motor, webhooks) implementan puertos. Distinto de Órbita, que es un monolito modular con handlers delgados.
- **Contrato primero**: cada servicio publica su OpenAPI y su Swagger UI; los clientes generan sus tipos desde ahí.
- **Eventos con outbox**: el cambio de estado y el evento se guardan en la misma transacción; un repartidor los entrega como webhooks firmados con reintentos. Nunca se pierde ni se inventa un evento.

## Seguridad (resumen)

Ver [threat-model.md](threat-model.md) y [SECURITY.md](../SECURITY.md). Aislamiento por organización en cada consulta, contraseñas con Argon2id, JWT firmados con Ed25519, refresh tokens rotativos con detección de reutilización, webhooks con HMAC y marca de tiempo, y protección contra SSRF al registrar URLs de webhooks.
