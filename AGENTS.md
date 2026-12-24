# AGENTS.md

Guía para agentes de IA (Claude Code, Codex, Cursor…) que trabajan en Clutch.

## Qué es

Torneos de esports amateur para LATAM. Monorepo con cuatro piezas: `services/api` (Go), `services/engine` (Rust), `apps/web` (React + TypeScript) y `apps/mobile` (Flutter). Arquitectura en [docs/architecture.md](docs/architecture.md).

## Reglas que no se rompen

1. **Organización primero:** toda consulta de datos de una organización filtra por su ID, tomado de la sesión y nunca del cuerpo.
2. **El motor es puro:** `services/engine` no tiene estado, red ni base de datos. Todo cambio de reglas lleva prueba de propiedades.
3. **Contrato publicado:** cada servicio publica su OpenAPI (Go: `openapi.yaml` escrito primero; Rust: `openapi.json` generado por utoipa) y una prueba falla si no coincide con las rutas. Los tipos de los clientes se generan.
4. **Eventos por outbox:** nada publica un webhook fuera de la transacción que cambió el estado.
5. **Seguridad:** URLs de usuario (webhooks) pasan por `WebhookInput.Validate` y se entregan solo con `webhook.NewClient`, que revisa la IP resuelta al conectar; los eventos llevan ids y alias, nunca correos; secretos solo por variables de entorno y cifrados en reposo; un control nuevo actualiza `docs/threat-model.md`.
6. **Idiomas:** interfaz en español e inglés; código e identificadores en inglés; documentación en español.
7. **PRs pequeños:** un PR por pieza, con commits convencionales y sus pruebas.

## Al terminar

Reporta qué cambió, qué pruebas corriste y su resultado, y lo que no pudiste verificar.
