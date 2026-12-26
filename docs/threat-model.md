# Modelo de amenazas (STRIDE)

Activos: cuentas de jugadores y organizadores, resultados de las partidas (son públicos y pueden tener premios), secretos de webhooks, disponibilidad durante un torneo en vivo.

| Amenaza | Ejemplo en Clutch | Control |
| --- | --- | --- |
| **S**uplantación | Alguien reporta un resultado como si fuera el rival, o roba una sesión | Access token JWT EdDSA de 15 minutos que solo acepta ese algoritmo (sin `none` ni confusión con HS256); refresh token de un solo uso, guardado como hash: reutilizar uno revoca toda la sesión; solo los dos participantes de la partida reportan |
| **T**ampering | Un organizador de otra organización cambia un resultado o un torneo | Cada caso de uso verifica el rol en la organización dueña del recurso (cargado desde la base, nunca del cuerpo); quien no es miembro recibe 404; pruebas de aislamiento por cada ruta |
| **R**epudio | "Yo no reporté eso" | Cada jugador reporta por su cuenta autenticada y su marcador queda guardado aparte en la partida hasta que coinciden; si no coinciden, decide la organización. Cuando la organización fija un resultado queda quién y cuándo (`resolved_by`, `resolved_at`), y la partida lo muestra |
| **I**nformación | Correos de jugadores expuestos en la vista pública del bracket | La vista pública solo muestra el alias del jugador |
| Enumeración de cuentas | Probar correos en el login para saber quién usa Clutch | Mismo error y mismo tiempo (Argon2id contra un hash ficticio) si el correo no existe. El registro sí dice «ese correo ya tiene una cuenta»: se acepta, con límite de intentos |
| **D**enegación | Inscripciones masivas con cuentas falsas o ráfagas de login | 10 intentos de registro o login por IP cada 5 minutos (en memoria, una instancia); cupo por torneo; check-in obligatorio; cuerpos de máximo 1 MiB |
| **E**levación | Un jugador arranca un torneo o resuelve una disputa | Roles por organización (dueño, admin, staff) verificados en el caso de uso, no en el cliente |
| Cruces arreglados | El organizador ordena las semillas para favorecer a alguien | Semillas al azar con `crypto/rand` en el momento de arrancar, dentro de la misma transacción que crea el bracket |
| Reporte copiado | Un jugador espera a ver el marcador del rival para «coincidir» con un resultado falso | La API solo dice quién ya reportó, nunca qué reportó, hasta que la partida termina |
| Carreras al reportar | Dos reportes simultáneos pisan el estado del bracket | Cada reporte bloquea el torneo (`FOR UPDATE`), carga el bracket completo y guarda solo lo que cambió; prueba con reportes simultáneos |
| Motor comprometido o con un error | El motor devuelve participantes inventados o enlaces rotos | La API trata su respuesta como dato externo: participantes ⊂ inscritos con check-in, códigos únicos y cortos, enlaces válidos y una cota de partidas por formato |
| SSRF (webhooks) | Registrar `http://169.254.169.254/` como webhook para leer metadatos de la nube, o un dominio que primero resuelve a una IP pública y después a una interna | Al registrar: solo `https`, dominio público, sin usuario ni IPs privadas. Al entregar: la IP ya resuelta se revisa justo antes de conectar (también IPv6, IPv4 mapeada y NAT64), sin proxy del entorno y sin seguir redirecciones. `WEBHOOK_ALLOW_PRIVATE` existe solo para desarrollo y la configuración de producción la rechaza |
| Abuso del motor | Peticiones enormes o masivas para tumbarlo | Cuerpo máximo de 64 KiB, 5 s por petición, 64 en vuelo; token compartido con la API (`ENGINE_TOKEN`, comparado en tiempo constante) |
| Reenvío de webhooks | Un atacante repite un webhook viejo | Firma HMAC-SHA256 sobre marca de tiempo + cuerpo; el receptor rechaza firmas con más de 5 minutos y descarta ids de evento ya vistos ([guía](webhooks.md)) |
| Robo de secretos de webhooks | Un volcado de la base expone los secretos de firma | Cifrados con AES-256-GCM (`WEBHOOK_KEY`, obligatoria en producción) y atados al id del webhook; la API solo muestra el secreto al crearlo |
| Fuga por webhooks | Un evento lleva datos personales a un tercero | Los eventos solo llevan ids y alias públicos; solo admin o dueño registran webhooks; máximo 10 por organización |

Este documento se actualiza en cada PR que agregue una superficie nueva.
