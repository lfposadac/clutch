# Consola web

`apps/web`: React 19 + TypeScript + Vite para organizadores. TanStack Query para los datos y React Router para las rutas.

## Cliente de la API

- Los tipos salen del contrato: `npm run api-types` genera `src/api/schema.d.ts` desde `services/api/openapi.yaml` con `openapi-typescript`. CI falla si el archivo no está al día. No se escriben tipos de la API a mano.
- `src/api/client.ts` (con `openapi-fetch`) es la única puerta a la red. ESLint prohíbe `fetch` directo y `localStorage` en el resto del código.
- Los errores de la API (RFC 9457) llegan como `ApiError`, con los errores por campo en `fields`. `Field` los muestra junto al campo con `aria-describedby`.

## Sesión

| Dato | Dónde | Por qué |
| --- | --- | --- |
| Access token (15 min) | Memoria | Un XSS no lo encuentra en el almacenamiento |
| Refresh token (un solo uso) | `sessionStorage` | Sobrevive a recargar la pestaña y se borra al cerrarla |
| Idioma | `sessionStorage` | Preferencia de la pestaña |

La renovación lleva **una sola petición en vuelo**. Si varias consultas encuentran vencido el token a la vez, solo una llega a `/v1/auth/refresh`. Esto importa porque el refresh token es de un solo uso: si se reutiliza, la API revoca la sesión entera. Ante un 401, el cliente renueva y reintenta una vez con una copia de la petición que guardó antes de enviarla.

Cambio aceptado: con un XSS, un atacante podría leer el refresh token de `sessionStorage`. Lo mitigan la CSP estricta (`script-src 'self'`, sin scripts en línea ni de terceros), la ausencia de analítica o SDK externos y la rotación con detección de reutilización. Una cookie `HttpOnly` necesitaría que la API y la web compartan dominio, y en los planes gratuitos previstos no es así.

## Diseño

La consola se mira con los ojos de quien juega y organiza torneos, no con los de un panel administrativo. Toma el lenguaje de las plataformas de competencia (FACEIT, start.gg) y de las transmisiones de ligas:

- **Fondo azul noche y naranja de acento.** El naranja marca lo que importa en una partida: la acción principal, el ganador de cada cruce, el campeón y el estado «En juego», con un punto que late (se detiene con `prefers-reduced-motion`).
- **Títulos condensados en mayúsculas** (Barlow Condensed), como los marcadores en pantalla. El texto corrido sigue en Space Grotesk.
- **Cada juego con su color.** Las tarjetas y la portada del torneo llevan una franja con la sigla y el color del juego (`GAME_ART` en `labels.ts`). No se usan logos ni arte de los juegos: son marcas de terceros. La franja es decorativa; el nombre del juego va siempre en texto.
- **Cupos a la vista.** Cada tarjeta muestra inscritos contra cupo con un `<meter>`.
- **Bracket de transmisión.** Las líneas unen cada ronda con la siguiente y el ganador de cada cruce queda resaltado con una barra.

El contraste AA de los colores base lo verifica `src/contrast.test.ts`.

## Seguridad del navegador

- CSP en `<meta>` para cualquier hosting estático. En Cloudflare Pages se envía además como cabecera desde `public/_headers`, junto con `frame-ancestors 'none'`, HSTS y `nosniff`.
- `connect-src` admite solo el propio origen y la API (`VITE_API_URL`).
- Sin cookies, sin analítica, sin fuentes externas: las fuentes (Space Grotesk y Barlow Condensed) van empaquetadas.

## Idiomas

`src/i18n/es.ts` define las claves; `en.ts` tiene el tipo `Messages` y TypeScript no compila si falta una. Una prueba verifica además que no haya textos vacíos. El idioma viaja a la API en `Accept-Language`.

## Accesibilidad

- `src/contrast.test.ts` lee la paleta de `styles.css` y exige contraste AA: 4,5:1 para texto y 3:1 para bordes de controles.
- Enlace para saltar al contenido, foco visible, etiquetas enlazadas a sus campos, errores con `role="alert"`.

## Pantallas

| Ruta | Qué hace |
| --- | --- |
| `/login`, `/register` | Cuenta |
| `/orgs` | Organizaciones del usuario y su rol; crear una |
| `/orgs/:org` | Torneos de la organización; crear uno |
| `/tournaments/:id` | Datos, transiciones de estado, arranque, inscritos, bracket (se refresca cada 10 s mientras se juega), disputas, tabla de la liga y campeón |
| `/orgs/:org/webhooks` | Solo admin o dueño: registrar (el secreto se muestra una vez), borrar y ver entregas |

## Demo pública

`VITE_DEMO=true` compila una versión que no necesita servidor, publicada en <https://lfposadac.github.io/clutch/>:

- `src/demo/server.ts` responde las rutas de `services/api/openapi.yaml` con datos en memoria (`src/demo/seed.ts`), con las mismas reglas de roles, estados e inscripciones. Una cuenta nueva no ve las organizaciones de otra.
- Los brackets y las tablas los genera el motor real (`services/engine/crates/bracket-wasm`), compilado con `scripts/build-engine.sh`.
- El avance de las partidas (`src/demo/bracket.ts`) traduce `internal/domain/bracket.go`; `src/demo/demo.test.ts` juega un torneo completo de doble eliminación con el motor.
- Los webhooks se registran, pero ninguna entrega sale a internet.
- `npm run engine` compila el motor antes de `npm test` (requiere el target `wasm32-unknown-unknown` y `wasm-bindgen-cli` 0.2.130).
- Las rutas van después de `#`, porque GitHub Pages no reescribe rutas dentro de una carpeta. En un build normal nada de esto existe: Vite descarta el código de la demo.

## Desarrollo

```bash
cd apps/web
npm install
VITE_API_PROXY=http://localhost:8080 npm run dev   # http://localhost:5174, /v1 va a la API
npm test && npm run lint && npm run typecheck
```
