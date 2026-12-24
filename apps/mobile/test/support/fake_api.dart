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

Map<String, dynamic> match(
  String id, {
  String code = 'W1-1',
  String stage = 'winners',
  int round = 1,
  String status = 'ready',
  List<String?> handles = const ['nova', 'rex'],
  List<bool> reported = const [false, false],
  Map<String, int>? score,
}) => {
  'id': id,
  'code': code,
  'stage': stage,
  'round': round,
  'position': 1,
  'status': status,
  'bye': handles.contains(null),
  'players': [
    for (final h in handles)
      h == null ? {'empty': true} : {'user_id': h == 'nova' ? 'u1' : 'u-$h', 'handle': h, 'empty': false},
  ],
  'score': score,
  'reported': reported,
};

/// Una API en memoria con sesión ya iniciada (refresh guardado).
class FakeApi {
  final tournaments = <String, Map<String, dynamic>>{};
  final registrations = <String, List<Map<String, dynamic>>>{};
  final matches = <String, List<Map<String, dynamic>>>{};
  final standings = <String, List<Map<String, dynamic>>>{};

  /// Lo que reportaría el rival de cada partida (para simular coincidencia o disputa).
  final opponentReport = <String, Map<String, int>>{};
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
    final rep = RegExp(r'^/v1/matches/([\w-]+)/report$').firstMatch(p);
    if (rep != null && req.method == 'POST') {
      final mt = matches.values.expand((l) => l).where((x) => x['id'] == rep[1]).firstOrNull;
      if (mt == null) return problem(404, 'No encontrado');
      if (mt['status'] == 'disputed') return problem(409, 'la partida está en disputa: decide la organización');
      final body = jsonDecode(req.body) as Map<String, dynamic>;
      final mine = {'score_a': body['score_a'] as int, 'score_b': body['score_b'] as int};
      final other = opponentReport[mt['id']];
      if (other == null) {
        mt['status'] = 'reported';
        mt['reported'] = [true, false];
      } else if (other['score_a'] == mine['score_a'] && other['score_b'] == mine['score_b']) {
        mt['status'] = 'completed';
        mt['score'] = mine;
        mt['reported'] = [true, true];
      } else {
        mt['status'] = 'disputed';
        mt['reported'] = [true, true];
      }
      return json(200, mt);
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
        case ('GET', '/matches'):
          return json(200, matches[id] ?? []);
        case ('GET', '/standings'):
          return json(200, standings[id] ?? []);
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
