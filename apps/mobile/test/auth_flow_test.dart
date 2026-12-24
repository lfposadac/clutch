import 'dart:convert';

import 'package:clutch_mobile/app.dart';
import 'package:clutch_mobile/core/api_client.dart';
import 'package:clutch_mobile/core/token_store.dart';
import 'package:clutch_mobile/providers.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';

/// La interfaz arranca en español sin depender del idioma de la máquina.
class _Spanish extends LocaleNotifier {
  @override
  Locale? build() => const Locale('es');
}

http.Response json(int status, Object body) =>
    http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json; charset=utf-8'});

Widget app(MockClientHandler handler, {RefreshStore? store}) => ProviderScope(
  overrides: [
    apiProvider.overrideWithValue(
      ApiClient(
        baseUri: Uri.parse('https://api.clutch.test'),
        store: store ?? MemoryRefreshStore(),
        httpClient: MockClient(handler),
      ),
    ),
    localeProvider.overrideWith(_Spanish.new),
  ],
  child: const ClutchApp(),
);

final session = {
  'access_token': 'a1',
  'refresh_token': 'r1',
  'expires_at': DateTime.now().add(const Duration(minutes: 15)).toUtc().toIso8601String(),
  'token_type': 'Bearer',
};
const me = {'id': 'u1', 'handle': 'nova', 'email': 'nova@clutch.test', 'created_at': '2026-12-24T00:00:00Z'};

void main() {
  testWidgets('validates, shows API field errors and signs in', (tester) async {
    var attempts = 0;
    await tester.pumpWidget(
      app((req) async {
        switch (req.url.path) {
          case '/v1/auth/login':
            attempts++;
            return attempts == 1
                ? json(401, {'type': 'about:blank', 'title': 'Correo o contraseña incorrectos', 'status': 401})
                : json(200, session);
          case '/v1/me':
            return json(200, me);
        }
        return json(404, {'type': 'about:blank', 'title': 'No encontrado', 'status': 404});
      }),
    );
    await tester.pumpAndSettle();
    expect(find.text('Entrar'), findsWidgets);

    await tester.tap(find.widgetWithText(FilledButton, 'Entrar'));
    await tester.pumpAndSettle();
    expect(find.text('Obligatorio'), findsNWidgets(2));

    await tester.enterText(find.widgetWithText(TextFormField, 'Correo'), 'nova@clutch.test');
    await tester.enterText(find.widgetWithText(TextFormField, 'Contraseña'), 'una-clave-larga');
    await tester.tap(find.widgetWithText(FilledButton, 'Entrar'));
    await tester.pumpAndSettle();
    expect(find.text('Correo o contraseña incorrectos'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, 'Entrar'));
    await tester.pumpAndSettle();
    expect(find.text('Torneos'), findsOneWidget);
  });

  testWidgets('restores a saved session on start and logs out', (tester) async {
    final store = MemoryRefreshStore()..token = 'r0';
    await tester.pumpWidget(
      app(store: store, (req) async {
        switch (req.url.path) {
          case '/v1/auth/refresh':
            return json(200, session);
          case '/v1/me':
            return json(200, me);
          case '/v1/auth/logout':
            return http.Response('', 204);
        }
        return json(404, {'type': 'about:blank', 'title': 'No encontrado', 'status': 404});
      }),
    );
    await tester.pumpAndSettle();
    expect(find.text('Torneos'), findsOneWidget);

    await tester.tap(find.byTooltip('Salir'));
    await tester.pumpAndSettle();
    expect(store.token, isNull);
    expect(find.widgetWithText(FilledButton, 'Entrar'), findsOneWidget);
  });

  testWidgets('switches the interface to English', (tester) async {
    await tester.pumpWidget(
      app(
        (req) async => switch (req.url.path) {
          '/v1/me' => json(200, me),
          '/v1/tournaments' => json(200, []),
          _ => json(200, session),
        },
      ),
    );
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextFormField, 'Correo'), 'nova@clutch.test');
    await tester.enterText(find.widgetWithText(TextFormField, 'Contraseña'), 'una-clave-larga');
    await tester.tap(find.widgetWithText(FilledButton, 'Entrar'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('English'));
    await tester.pumpAndSettle();
    expect(find.text('Tournaments'), findsOneWidget);
    expect(find.text('All'), findsOneWidget);
  });
}
