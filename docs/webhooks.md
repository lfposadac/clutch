# Webhooks

Clutch avisa a otros sistemas (por ejemplo LobbyCO) cuando algo pasa en los torneos de una organización. Los administra un admin o el dueño de la organización desde `POST /v1/orgs/{org}/webhooks`.

## Eventos

| Evento | Cuándo |
| --- | --- |
| `tournament.started` | El organizador arrancó el torneo y el bracket quedó armado |
| `match.completed` | Una partida terminó: los dos jugadores coincidieron o la organización la resolvió. Los byes no se publican |
| `tournament.completed` | Se jugó la última partida. En eliminación trae al campeón; en liga, `champion` es `null` (la tabla está en `/standings`) |

Cada entrega es un `POST` con un cuerpo como este:

```json
{
  "id": "7f1c…",
  "type": "match.completed",
  "created_at": "2026-12-23T23:28:26.31Z",
  "data": {
    "tournament_id": "f5eb…",
    "match_id": "814d…",
    "code": "W1-1",
    "stage": "winners",
    "round": 1,
    "players": [{ "user_id": "9d2b…", "handle": "nova" }, { "user_id": "cbcc…", "handle": "kairo" }],
    "score": { "score_a": 2, "score_b": 0 },
    "winner_id": "9d2b…"
  }
}
```

Los eventos solo llevan identificadores y alias públicos: nunca correos.

## Cabeceras

| Cabecera | Contenido |
| --- | --- |
| `Clutch-Event` | Tipo de evento |
| `Clutch-Event-Id` | Id del evento: el mismo en todos los reintentos |
| `Clutch-Delivery` | Id de la entrega (para soporte) |
| `Clutch-Signature` | `t=<unix>,v1=<hex>` |

## Verificar la firma

`v1` es HMAC-SHA256 con el secreto del webhook (`whsec_…`, se muestra una sola vez al crearlo) sobre `"<t>.<cuerpo crudo>"`. Quien recibe debe:

1. Calcular el HMAC sobre el cuerpo **tal como llegó**, antes de parsear el JSON.
2. Compararlo en tiempo constante.
3. Rechazar si `t` tiene más de 5 minutos de diferencia con su reloj (reenvíos).
4. Guardar `id` y responder 2xx sin reprocesar si ya lo vio (los reintentos repiten el evento).

```go
// La misma función que usan las pruebas: services/api/internal/adapters/webhook/sign.go
err := webhook.Verify(secret, r.Header.Get("Clutch-Signature"), body, time.Now(), 5*time.Minute)
```

```python
import hashlib, hmac, time

def verify(secret: bytes, header: str, body: bytes, tolerance=300) -> bool:
    parts = dict(p.split("=", 1) for p in header.split(","))
    t, v1 = parts.get("t", ""), parts.get("v1", "")
    if not t.isdigit() or abs(time.time() - int(t)) > tolerance:
        return False
    expected = hmac.new(secret, f"{t}.".encode() + body, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, v1)
```

## Entregas y reintentos

- Una entrega cuenta si la respuesta es 2xx en menos de 10 segundos. Las redirecciones **no** se siguen (cuentan como fallo).
- Si falla, se reintenta a los 30 s, 2 min, 10 min, 30 min, 1 h, 3 h, 6 h y 12 h; después queda `failed`.
- El orden no está garantizado entre eventos: usa `created_at` y los ids.
- `GET /v1/orgs/{org}/webhooks/{webhook}/deliveries` muestra las últimas 50 entregas con su estado, intentos y último código.

## Por dentro

- **Outbox:** las entregas se escriben en la misma transacción que el cambio que las origina. Si arrancar el torneo o cerrar la partida se revierte, el evento tampoco existe; si la API se cae justo después, el evento sigue en la base y se entrega al volver.
- **Repartidor:** cada 5 s reclama hasta 20 entregas vencidas con `FOR UPDATE SKIP LOCKED` y las reserva un minuto, así varias instancias no entregan lo mismo y nada queda bloqueado si una muere a mitad.
- **SSRF:** al registrar, solo `https` con dominio público (ni `localhost`, ni `.internal`, ni IPs privadas). Al entregar, el cliente revisa la **IP ya resuelta** justo antes de conectar, así un DNS que cambie de respuesta (rebinding) tampoco alcanza la red interna, los metadatos de la nube (`169.254.169.254`) ni loopback. Sin proxy del entorno y sin seguir redirecciones.
- **Secretos:** se guardan cifrados con AES-256-GCM (`WEBHOOK_KEY`), atados al id del webhook.
