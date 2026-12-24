# ADR 0003: los dos jugadores reportan y la organización decide las disputas

Estado: aceptada

## Contexto

En torneos amateur no hay árbitro por partida. El organizador no puede cargar cada marcador a mano, pero tampoco se puede confiar en lo que diga un solo jugador.

## Decisión

- Cada jugador de la partida reporta el marcador (en el orden A-B del bracket). La partida queda `reported` con el primero y termina cuando el segundo coincide.
- Si no coinciden, la partida queda `disputed` y solo staff, admin o dueño de la organización la resuelve con `POST /v1/matches/{id}/resolve`. La resolución también sirve para cargar un resultado sin esperar a los jugadores (por ejemplo, un walkover).
- Hasta que la partida termina, la API solo expone **quién** reportó, nunca **qué** reportó, para que nadie copie el marcador del rival.
- No hay empates en eliminación; en liga sí (3 puntos por victoria, 1 por empate, ADR 0002).
- El bracket vive en la base como filas de `matches`. El motor Rust solo lo **genera** (y calcula la tabla de una liga); el avance de ganadores y perdedores lo hace el dominio de la API dentro de una transacción que bloquea el torneo.

## Consecuencias

- Un torneo puede jugarse sin intervención del organizador si los jugadores coinciden.
- El avance no depende de que el motor esté disponible: solo arrancar el torneo y la tabla de la liga lo necesitan.
- Un jugador que no reporta bloquea su partida; el organizador la resuelve. Un plazo con walkover automático queda para más adelante.
