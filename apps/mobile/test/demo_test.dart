import 'dart:convert';
import 'dart:io';

import 'package:clutch_mobile/demo/demo_api.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:yaml/yaml.dart';

/// La demo responde con las mismas formas del contrato y aplica las reglas de
/// reporte de la API.
void main() {
  final api = DemoApi();
  const base = 'https://demo.clutch.invalid';

  Future<http.Response> call(String method, String path, [Object? body]) async {
    final req = http.Request(method, Uri.parse('$base$path'));
    if (body != null) req.body = jsonEncode(body);
    return http.Response.fromStream(await api.client.send(req));
  }

  Future<dynamic> get(String path) async => jsonDecode((await call('GET', path)).body);

  final spec = loadYaml(File('../../services/api/openapi.yaml').readAsStringSync()) as YamlMap;
  List<String> required(String schema) =>
      ((spec['components']['schemas'][schema] as YamlMap)['required'] as YamlList).cast<String>();

  test('only the demo account signs in', () async {
    expect(
      (await call('POST', '/v1/auth/login', {'email': DemoApi.email, 'password': DemoApi.password})).statusCode,
      200,
    );
    expect((await call('POST', '/v1/auth/login', {'email': DemoApi.email, 'password': 'otra'})).statusCode, 401);
    expect((await call('POST', '/v1/auth/register', {'email': 'x@y.z'})).statusCode, 403);
  });

  test('answers with every required field of the contract', () async {
    final tournaments = await get('/v1/tournaments') as List<dynamic>;
    expect(tournaments, hasLength(5));
    for (final t in tournaments.cast<Map<String, dynamic>>()) {
      expect(t.keys, containsAll(required('Tournament')), reason: t['name'] as String);
      for (final m in (await get('/v1/tournaments/${t['id']}/matches') as List<dynamic>).cast<Map<String, dynamic>>()) {
        expect(m.keys, containsAll(required('Match')), reason: m['code'] as String);
      }
      for (final r in (await get('/v1/tournaments/${t['id']}/registrations') as List<dynamic>)) {
        expect((r as Map<String, dynamic>).keys, containsAll(required('Registration')));
      }
    }
    for (final r in (await get('/v1/tournaments/fc/standings') as List<dynamic>)) {
      expect((r as Map<String, dynamic>).keys, containsAll(required('StandingRow')));
    }
    expect((await get('/v1/tournaments?game=valorant') as List<dynamic>), hasLength(1));
  });

  test('a matching report completes the match and sends the winner on', () async {
    final matches = (await get('/v1/tournaments/valorant/matches') as List<dynamic>).cast<Map<String, dynamic>>();
    final semi = matches.firstWhere((m) => m['code'] == 'W2-1');
    final res = await call('POST', '/v1/matches/${semi['id']}/report', {'score_a': 2, 'score_b': 1});
    expect(jsonDecode(res.body)['status'], 'completed');
    final after = (await get('/v1/tournaments/valorant/matches') as List<dynamic>).cast<Map<String, dynamic>>();
    final finale = after.firstWhere((m) => m['code'] == 'W3-1');
    expect(finale['status'], 'ready');
    expect(finale['players'][0]['handle'], 'demo_jugador');
  });

  test('a different report goes to dispute; without the rival it waits', () async {
    final fresh = DemoApi();
    Future<Map<String, dynamic>> report(String t, String code, int a, int b) async {
      final req = http.Request('GET', Uri.parse('$base/v1/tournaments/$t/matches'));
      final list = jsonDecode((await http.Response.fromStream(await fresh.client.send(req))).body) as List<dynamic>;
      final m = list.cast<Map<String, dynamic>>().firstWhere((x) => x['code'] == code);
      final post = http.Request('POST', Uri.parse('$base/v1/matches/${m['id']}/report'))
        ..body = jsonEncode({'score_a': a, 'score_b': b});
      return jsonDecode((await http.Response.fromStream(await fresh.client.send(post))).body) as Map<String, dynamic>;
    }

    expect((await report('valorant', 'W2-1', 0, 2))['status'], 'disputed');
    expect((await report('fc', 'R3-1', 1, 0))['status'], 'reported');
    expect((await report('fc', 'R3-2', 1, 0))['status'], 403, reason: 'no juega esa partida');
  });

  test('registers, withdraws and checks in', () async {
    expect((await call('POST', '/v1/tournaments/sf6/registrations')).statusCode, 201);
    expect((await call('POST', '/v1/tournaments/sf6/registrations')).statusCode, 409);
    expect((await call('DELETE', '/v1/tournaments/sf6/registrations/me')).statusCode, 204);
    expect((await call('POST', '/v1/tournaments/rocket/check-in')).statusCode, 204);
    expect((await call('POST', '/v1/tournaments/sf6/check-in')).statusCode, 409);
  });
}
