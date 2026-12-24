import 'dart:convert';

import 'package:clutch_mobile/core/api_client.dart';
import 'package:clutch_mobile/core/problem.dart';
import 'package:clutch_mobile/core/token_store.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

Map<String, dynamic> session(int n, {Duration ttl = const Duration(minutes: 15)}) => {
  'access_token': 'a$n',
  'refresh_token': 'r$n',
  'expires_at': DateTime.now().add(ttl).toUtc().toIso8601String(),
  'token_type': 'Bearer',
};

http.Response json(int status, Object body) =>
    http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

void main() {
  late MemoryRefreshStore store;
  setUp(() => store = MemoryRefreshStore());

  ApiClient client(MockClientHandler handler) => ApiClient(
    baseUri: Uri.parse('https://api.clutch.test'),
    store: store,
    httpClient: MockClient(handler),
    language: () => 'en',
  );

  test('login keeps the refresh token in the store and the access token in memory', () async {
    final seen = <http.Request>[];
    final api = client((req) async {
      seen.add(req);
      return req.url.path == '/v1/auth/login' ? json(200, session(1)) : json(200, {'ok': true});
    });
    await api.login('nova@clutch.test', 'una-clave-larga');
    expect(store.token, 'r1');
    await api.get('/v1/me');
    expect(seen.last.headers['Authorization'], 'Bearer a1');
    expect(seen.last.headers['Accept-Language'], 'en');
    expect(seen.first.headers.containsKey('Authorization'), isFalse);
  });

  test('concurrent requests share a single refresh', () async {
    store.token = 'r1';
    var refreshes = 0;
    final api = client((req) async {
      if (req.url.path == '/v1/auth/refresh') {
        refreshes++;
        expect(jsonDecode(req.body), {'refresh_token': 'r1'});
        await Future<void>.delayed(const Duration(milliseconds: 20));
        return json(200, session(2));
      }
      expect(req.headers['Authorization'], 'Bearer a2');
      return json(200, []);
    });
    await Future.wait(List.generate(10, (_) => api.get('/v1/tournaments')));
    expect(refreshes, 1);
    expect(store.token, 'r2');
  });

  test('a 401 renews once and retries with the same body', () async {
    store.token = 'r1';
    final calls = <String>[];
    final api = client((req) async {
      calls.add('${req.url.path} ${req.headers['Authorization'] ?? '-'} ${req.body}');
      if (req.url.path == '/v1/auth/refresh') {
        return json(200, session(calls.where((c) => c.startsWith('/v1/auth/refresh')).length + 1));
      }
      return req.headers['Authorization'] == 'Bearer a3'
          ? json(200, {'status': 'reported'})
          : json(401, {'type': 'about:blank', 'title': 'Sesión vencida', 'status': 401});
    });
    final out = await api.post('/v1/matches/m1/report', {'score_a': 2, 'score_b': 1});
    expect(out, {'status': 'reported'});
    expect(calls, [
      '/v1/auth/refresh - {"refresh_token":"r1"}',
      '/v1/matches/m1/report Bearer a2 {"score_a":2,"score_b":1}',
      '/v1/auth/refresh - {"refresh_token":"r2"}',
      '/v1/matches/m1/report Bearer a3 {"score_a":2,"score_b":1}',
    ]);
  });

  test('a rejected refresh ends the session', () async {
    store.token = 'r1';
    var lost = false;
    final api = client((req) async => json(401, {'type': 'about:blank', 'title': 'Sesión revocada', 'status': 401}))
      ..onSessionLost = () => lost = true;
    await expectLater(api.get('/v1/me'), throwsA(isA<ApiException>().having((e) => e.status, 'status', 401)));
    expect(lost, isTrue);
    expect(store.token, isNull);
    expect(await api.hasSession(), isFalse);
  });

  test('problem details become field errors', () async {
    final api = client(
      (req) async => json(400, {
        'type': 'about:blank',
        'title': 'Datos inválidos',
        'status': 400,
        'errors': [
          {'field': 'handle', 'message': 'ya está en uso'},
        ],
      }),
    );
    await expectLater(
      api.register('a@b.co', 'nova', 'una-clave-larga'),
      throwsA(isA<ApiException>().having((e) => e.fields, 'fields', {'handle': 'ya está en uso'})),
    );
  });

  test('network failures are reported as such', () async {
    final api = client((req) async => throw http.ClientException('sin red'));
    await expectLater(
      api.login('a@b.co', 'x'),
      throwsA(isA<ApiException>().having((e) => e.isNetwork, 'network', isTrue)),
    );
  });

  test('logout clears the session even if the API fails', () async {
    store.token = 'r1';
    final api = client((req) async => json(500, {'type': 'about:blank', 'title': 'Error', 'status': 500}));
    await api.logout();
    expect(store.token, isNull);
  });
}
