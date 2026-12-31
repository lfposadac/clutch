# App de jugadores

`apps/mobile`: Flutter (Android, iOS y web) para jugadores. Usa Riverpod para el estado, go_router para la navegación y `http` para la API.

## Estructura

| Ruta | Qué hay |
| --- | --- |
| `lib/core/api_client.dart` | Única puerta a la API: token, renovación, errores RFC 9457 |
| `lib/core/token_store.dart` | Dónde vive el refresh token |
| `lib/models/` | Modelos de la API escritos a mano, cada uno con la lista de campos que lee |
| `lib/features/<pantalla>/` | Pantallas |
| `lib/l10n/app_es.arb`, `app_en.arb` | Textos en español (plantilla) e inglés |
| `lib/theme.dart` | Misma paleta que la consola web |

## Contrato

Para Dart no hay un generador de tipos que funcione sin Java, así que los modelos se escriben a mano. `test/contract_test.dart` lee `services/api/openapi.yaml` y exige que cada campo que lee un modelo exista en su schema y sea obligatorio. Si la API cambia o quita un campo, la CI de la app falla.

## Sesión

| Dato | Dónde |
| --- | --- |
| Access token (15 min) | Memoria |
| Refresh token (un solo uso) | `flutter_secure_storage`: Keychain en iOS, Keystore en Android |

Igual que en la web, la renovación va con **una sola petición en vuelo** y ante un 401 se renueva y se reintenta una vez con el mismo cuerpo. Si la API rechaza la renovación, la app borra el token y vuelve al inicio de sesión.

## Red y Android

- `API_URL` se pasa al compilar: `--dart-define=API_URL=https://...`. En una compilación de producción la app se niega a arrancar si no es https.
- En producción Android no permite tráfico sin cifrar y solo confía en las CA del sistema, no en las que instale el usuario (`res/xml/network_security_config.xml`). En debug permite HTTP solo hacia `10.0.2.2` y `localhost`, para la API local.
- `allowBackup="false"`, para que la copia de seguridad del teléfono no se lleve los datos de la app.
- La plantilla de Flutter solo pone el permiso de internet en debug. Aquí está en el manifiesto principal; sin él, la versión de producción no tendría red.

## Demo

Con `--dart-define=DEMO=true` la app no usa la red: `lib/demo/demo_api.dart` responde en memoria con las mismas formas del contrato (lo verifica `test/demo_test.dart` contra `openapi.yaml`) y aplica las reglas de reporte de la API: si el rival ya reportó lo mismo la partida termina y el ganador pasa a la siguiente; si no coincide, queda en disputa. Los brackets y la tabla vienen armados en los datos, porque en la app no corre el motor. La cuenta de demostración es la misma de la consola y viene escrita.

`scripts/build-demo.sh` arma la consola y la app juntas para <https://lfposadac.github.io/clutch/> (la app en `/clutch/app/`). El build no descarga CanvasKit de un CDN (`--no-web-resources-cdn`) y se publica sin símbolos de depuración ni los renderizadores de la compilación a WebAssembly.

## Desarrollo

```bash
cd apps/mobile
flutter pub get
flutter run --dart-define=API_URL=http://10.0.2.2:8080   # emulador de Android
flutter run -d chrome --dart-define=API_URL=http://localhost:8080
flutter test && flutter analyze
```
