import 'dart:convert';

import 'package:clutch_mobile/app.dart';
import 'package:clutch_mobile/core/api_client.dart';
import 'package:clutch_mobile/core/token_store.dart';
import 'package:clutch_mobile/providers.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';

/// La interfaz arranca en español sin depender del idioma de la máquina.
class Spanish extends LocaleNotifier {
  @override
  Locale? build() => const Locale('es');
}

http.Response json(int status, Object body) =>
    http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json; charset=utf-8'});

http.Response problem(int status, String title) =>
    json(status, {'type': 'about:blank', 'title': title, 'status': status});

final session = {
  'access_token': 'a1',
  'refresh_token': 'r1',
  'expires_at': DateTime.now().add(const Duration(minutes: 15)).toUtc().toIso8601String(),
  'token_type': 'Bearer',
};
const me = {'id': 'u1', 'handle': 'nova', 'email': 'nova@clutch.test', 'created_at': '2026-12-24T00:00:00Z'};

Map<String, dynamic> tournament(
  String id, {
  String status = 'registration',
  String game = 'valorant',
  int registered = 0,
}) => {
  'id': id,
  'org_id': 'o1',
  'org_name': 'Liga Antioquia',
  'name': 'Copa $id',
  'game': game,
  'format': 'single_elimination',
  'status': status,
  'region': 'co',
  'rules': 'Mejor de 3',
  'max_players': 8,
  'registered': registered,
  'starts_at': '2027-01-10T00:00:00Z',
  'created_at': '2026-12-20T00:00:00Z',
};

/// Una API en memoria con sesión ya iniciada (refresh guardado).
class FakeApi {
  final tournaments = <String, Map<String, dynamic>>{};
  final registrations = <String, List<Map<String, dynamic>>>{};
  final requests = <http.Request>[];

  Future<http.Response> handle(http.Request req) async {
    requests.add(req);
    final p = req.url.path;
    if (p == '/v1/auth/refresh') return json(200, session);
    if (p == '/v1/me') return json(200, me);
    if (p == '/v1/tournaments' && req.method == 'GET') {
      final game = req.url.queryParameters['game'];
      return json(200, [
        for (final t in tournaments.values)
          if (game == null || t['game'] == game) t,
      ]);
    }
    final m = RegExp(r'^/v1/tournaments/(\w+)(/.*)?$').firstMatch(p);
    if (m != null && tournaments.containsKey(m[1])) {
      final id = m[1]!, rest = m[2] ?? '', t = tournaments[id]!, regs = registrations.putIfAbsent(id, () => []);
      switch ((req.method, rest)) {
        case ('GET', ''):
          return json(200, {...t, 'registered': regs.length});
        case ('GET', '/registrations'):
          return json(200, regs);
        case ('POST', '/registrations'):
          regs.add({'user_id': 'u1', 'handle': 'nova', 'checked_in': false, 'registered_at': '2026-12-24T00:00:00Z'});
          return json(201, regs.last);
        case ('DELETE', '/registrations/me'):
          regs.removeWhere((r) => r['user_id'] == 'u1');
          return http.Response('', 204);
        case ('POST', '/check-in'):
          if (t['status'] != 'check_in') return problem(409, 'El check-in no está abierto');
          for (final r in regs) {
            if (r['user_id'] == 'u1') r['checked_in'] = true;
          }
          return http.Response('', 204);
      }
    }
    return problem(404, 'No encontrado');
  }

  Widget app() => ProviderScope(
    overrides: [
      apiProvider.overrideWithValue(
        ApiClient(
          baseUri: Uri.parse('https://api.clutch.test'),
          store: MemoryRefreshStore()..token = 'r0',
          httpClient: MockClient(handle),
        ),
      ),
      localeProvider.overrideWith(Spanish.new),
    ],
    child: const ClutchApp(),
  );
}
