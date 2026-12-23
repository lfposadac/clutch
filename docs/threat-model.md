# Modelo de amenazas (STRIDE)

Activos: cuentas de jugadores y organizadores, resultados de las partidas (son públicos y pueden tener premios), secretos de webhooks, disponibilidad durante un torneo en vivo.

| Amenaza | Ejemplo en Clutch | Control |
| --- | --- | --- |
| **S**uplantación | Alguien reporta un resultado como si fuera el rival | JWT Ed25519 de vida corta; solo los dos participantes de la partida reportan; refresh tokens rotativos con detección de reutilización |
| **T**ampering | Un organizador de otra organización cambia un resultado | Toda consulta filtra por organización; pruebas de aislamiento por cada ruta |
| **R**epudio | "Yo no reporté eso" | Bitácora de reportes y resoluciones con usuario, hora e IP |
| **I**nformación | Correos de jugadores expuestos en la vista pública del bracket | La vista pública solo muestra el alias del jugador |
| **D**enegación | Inscripciones masivas con cuentas falsas o ráfagas de login | Límites por IP y por cuenta; cupo por torneo; check-in obligatorio |
| **E**levación | Un jugador arranca un torneo o resuelve una disputa | Roles por organización (dueño, admin, staff) verificados en el caso de uso, no en el cliente |
| SSRF (webhooks) | Registrar `http://169.254.169.254/` como webhook para leer metadatos de la nube | Solo `https`, resolución DNS y bloqueo de rangos privados, de loopback y link-local en cada entrega |
| Abuso del motor | Peticiones enormes o masivas para tumbarlo | Cuerpo máximo de 64 KiB, 5 s por petición, 64 en vuelo; token compartido con la API (`ENGINE_TOKEN`, comparado en tiempo constante) |
| Reenvío de webhooks | Un atacante repite un webhook viejo | Firma HMAC-SHA256 sobre marca de tiempo + cuerpo; el receptor rechaza firmas con más de 5 minutos |

Este documento se actualiza en cada PR que agregue una superficie nueva.
