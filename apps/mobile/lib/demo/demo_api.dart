import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

/// API de demostración que corre dentro de la app (`--dart-define=DEMO=true`):
/// la vista del jugador sobre la misma liga ficticia de la consola web, sin
/// servidor. Responde con las mismas formas del contrato
/// (`services/api/openapi.yaml`); los brackets ya vienen armados en los datos
/// porque aquí no corre el motor.
class DemoApi {
  DemoApi() {
    _seed();
  }

  static const email = 'demo@clutch.dev';
  static const password = 'demo-clutch-2026';
  static const meId = '00000000-0000-4000-8000-000000000001';

  final _tournaments = <String, Map<String, dynamic>>{};
  final _registrations = <String, List<Map<String, dynamic>>>{};
  final _matches = <String, List<Map<String, dynamic>>>{};
  final _standings = <String, List<Map<String, dynamic>>>{};

  /// Lo que ya reportó el rival en cada partida, y adónde pasa el ganador.
  final _rivalReport = <String, Map<String, int>>{};
  final _next = <String, (String, int)>{};

  late final http.Client client = MockClient(_handle);

  int _ids = 1;
  String _id() => '00000000-0000-4000-8000-${(++_ids).toString().padLeft(12, '0')}';

  final _players = <String, String>{};
  String _player(String handle) => _players.putIfAbsent(handle, _id);

  static http.Response _json(int status, Object body) =>
      http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json; charset=utf-8'});

  static http.Response _problem(int status, String title) =>
      _json(status, {'type': 'about:blank', 'title': title, 'status': status});

  Map<String, dynamic> _session() => {
    'access_token': 'demo-access',
    'refresh_token': 'demo-refresh',
    'expires_at': DateTime.now().add(const Duration(minutes: 15)).toUtc().toIso8601String(),
    'token_type': 'Bearer',
  };

  Future<http.Response> _handle(http.Request req) async {
    final p = req.url.path;
    switch ((req.method, p)) {
      case ('POST', '/v1/auth/login'):
        final b = jsonDecode(req.body) as Map<String, dynamic>;
        if (b['email'] == email && b['password'] == password) return _json(200, _session());
        return _problem(401, 'Correo o contraseña incorrectos');
      case ('POST', '/v1/auth/register'):
        return _problem(403, 'En la demo no se crean cuentas: entra con la cuenta de demostración');
      case ('POST', '/v1/auth/refresh'):
        return _json(200, _session());
      case ('POST', '/v1/auth/logout'):
        return http.Response('', 204);
      case ('GET', '/v1/me'):
        return _json(200, {'id': meId, 'handle': 'demo_jugador', 'email': email, 'created_at': '2026-12-01T00:00:00Z'});
      case ('GET', '/v1/tournaments'):
        final game = req.url.queryParameters['game'];
        return _json(200, [
          for (final t in _tournaments.values)
            if (game == null || t['game'] == game) _withCount(t),
        ]);
    }

    final report = RegExp(r'^/v1/matches/([\w-]+)/report$').firstMatch(p);
    if (report != null && req.method == 'POST') {
      return _report(report[1]!, jsonDecode(req.body) as Map<String, dynamic>);
    }

    final m = RegExp(r'^/v1/tournaments/([\w-]+)(/.*)?$').firstMatch(p);
    final t = m == null ? null : _tournaments[m[1]];
    if (t == null) return _problem(404, 'No encontrado');
    final id = m![1]!, regs = _registrations.putIfAbsent(id, () => []);
    switch ((req.method, m[2] ?? '')) {
      case ('GET', ''):
        return _json(200, _withCount(t));
      case ('GET', '/registrations'):
        return _json(200, regs);
      case ('POST', '/registrations'):
        if (t['status'] != 'registration') return _problem(409, 'Las inscripciones están cerradas');
        if (regs.any((r) => r['user_id'] == meId)) return _problem(409, 'Ya estás inscrito');
        if (regs.length >= (t['max_players'] as int)) return _problem(409, 'El torneo está lleno');
        final r = _registration(meId, 'demo_jugador');
        regs.add(r);
        return _json(201, r);
      case ('DELETE', '/registrations/me'):
        regs.removeWhere((r) => r['user_id'] == meId);
        return http.Response('', 204);
      case ('POST', '/check-in'):
        if (t['status'] != 'check_in') return _problem(409, 'El check-in no está abierto');
        final mine = regs.where((r) => r['user_id'] == meId).firstOrNull;
        if (mine == null) return _problem(409, 'No estás inscrito');
        mine['checked_in'] = true;
        return http.Response('', 204);
      case ('GET', '/matches'):
        return _json(200, _matches[id] ?? const []);
      case ('GET', '/standings'):
        return _json(200, _standings[id] ?? const []);
    }
    return _problem(404, 'No encontrado');
  }

  Map<String, dynamic> _withCount(Map<String, dynamic> t) => {...t, 'registered': _registrations[t['id']]?.length ?? 0};

  /// Reporte del jugador, con las reglas de domain/bracket.go: si el rival ya
  /// reportó lo mismo, la partida termina y el ganador pasa a la siguiente; si
  /// no coincide, queda en disputa; si no ha reportado, queda esperándolo.
  http.Response _report(String matchId, Map<String, dynamic> body) {
    final mt = _matches.values.expand((l) => l).where((x) => x['id'] == matchId).firstOrNull;
    if (mt == null) return _problem(404, 'No encontrado');
    final players = mt['players'] as List<dynamic>;
    final side = players.indexWhere((x) => (x as Map<String, dynamic>)['user_id'] == meId);
    if (side < 0) return _problem(403, 'Solo los jugadores de la partida reportan el resultado');
    if (mt['status'] != 'ready' && mt['status'] != 'reported') {
      return _problem(
        409,
        mt['status'] == 'disputed'
            ? 'La partida está en disputa: decide la organización'
            : 'La partida no admite reportes',
      );
    }
    final a = body['score_a'], b = body['score_b'];
    if (a is! int || b is! int || a < 0 || b < 0) return _problem(400, 'Marcador inválido');
    final mine = {'score_a': a, 'score_b': b};
    final rival = _rivalReport[matchId];
    final reported = [...(mt['reported'] as List<dynamic>).cast<bool>()]..[side] = true;
    mt['reported'] = reported;
    if (rival == null) {
      mt['status'] = 'reported';
    } else if (rival['score_a'] == a && rival['score_b'] == b && a != b) {
      mt['status'] = 'completed';
      mt['score'] = mine;
      final winner = players[a > b ? 0 : 1] as Map<String, dynamic>;
      mt['winner_id'] = winner['user_id'];
      final next = _next[matchId];
      if (next != null) {
        final nm = _matches.values.expand((l) => l).firstWhere((x) => x['id'] == next.$1);
        (nm['players'] as List<dynamic>)[next.$2] = {
          'user_id': winner['user_id'],
          'handle': winner['handle'],
          'empty': false,
        };
        nm['status'] = 'ready';
      }
    } else {
      mt['status'] = 'disputed';
    }
    return _json(200, mt);
  }

  Map<String, dynamic> _registration(String userId, String handle, {bool checkedIn = false}) => {
    'user_id': userId,
    'handle': handle,
    'checked_in': checkedIn,
    'registered_at': '2026-12-20T00:00:00Z',
  };

  Map<String, dynamic> _slot(String? handle) => handle == null
      ? {'empty': false}
      : {'user_id': handle == 'demo_jugador' ? meId : _player(handle), 'handle': handle, 'empty': false};

  Map<String, dynamic> _match(
    String tournament,
    String code,
    String stage,
    int round,
    int position,
    String? a,
    String? b, {
    List<int>? score,
    String status = 'completed',
    List<bool>? reported,
  }) {
    final m = <String, dynamic>{
      'id': _id(),
      'code': code,
      'stage': stage,
      'round': round,
      'position': position,
      'status': score != null ? 'completed' : status,
      'bye': false,
      'players': [_slot(a), _slot(b)],
      'score': score == null ? null : {'score_a': score[0], 'score_b': score[1]},
      'reported': reported ?? [score != null, score != null],
      'resolution': null,
    };
    if (score != null) m['winner_id'] = (m['players'] as List<dynamic>)[score[0] > score[1] ? 0 : 1]['user_id'];
    _matches.putIfAbsent(tournament, () => []).add(m);
    return m;
  }

  void _tournament(
    String id,
    String org,
    String name,
    String game,
    String format,
    String status,
    String region,
    int maxPlayers,
    int startsInDays,
    List<String> players, {
    String rules = '',
    int checkedIn = 0,
  }) {
    final start = DateTime.now().toUtc().add(Duration(days: startsInDays));
    _tournaments[id] = {
      'id': id,
      'org_id': org,
      'org_name': org == 'caribe' ? 'Copa Caribe' : 'Liga Andina',
      'name': name,
      'game': game,
      'format': format,
      'status': status,
      'region': region,
      'rules': rules,
      'max_players': maxPlayers,
      'registered': players.length,
      'starts_at': DateTime.utc(start.year, start.month, start.day + 1).toIso8601String(), // 19:00 del día en Colombia
      'created_at': '2026-12-01T00:00:00Z',
    };
    _registrations[id] = [
      for (final (i, h) in players.indexed)
        _registration(h == 'demo_jugador' ? meId : _player(h), h, checkedIn: i < checkedIn),
    ];
  }

  void _seed() {
    // En juego: semifinal lista para reportar; el rival ya dio su marcador.
    _tournament(
      'valorant',
      'andina',
      'Copa Valorant Medellín',
      'valorant',
      'single_elimination',
      'in_progress',
      'co',
      8,
      -1,
      ['demo_jugador', 'condor77', 'ParceroAim', 'luzbel', 'kRaken.mde', 'tinto_frio', 'nova_cali', 'zorro_andino'],
      rules:
          'Mejor de 3 mapas. Reporten el marcador apenas termine la partida; si no coinciden, decide la organización.',
      checkedIn: 8,
    );
    _match('valorant', 'W1-1', 'winners', 1, 1, 'demo_jugador', 'condor77', score: [2, 0]);
    _match('valorant', 'W1-2', 'winners', 1, 2, 'ParceroAim', 'luzbel', score: [2, 1]);
    _match('valorant', 'W1-3', 'winners', 1, 3, 'kRaken.mde', 'tinto_frio', score: [2, 0]);
    _match('valorant', 'W1-4', 'winners', 1, 4, 'nova_cali', 'zorro_andino', score: [1, 2]);
    final semi = _match(
      'valorant',
      'W2-1',
      'winners',
      2,
      1,
      'demo_jugador',
      'ParceroAim',
      status: 'reported',
      reported: [false, true],
    );
    _rivalReport[semi['id'] as String] = {'score_a': 2, 'score_b': 1};
    _match('valorant', 'W2-2', 'winners', 2, 2, 'kRaken.mde', 'zorro_andino', score: [2, 0]);
    final fin = _match(
      'valorant',
      'W3-1',
      'winners',
      3,
      1,
      null,
      'kRaken.mde',
      status: 'pending',
      reported: [false, false],
    );
    _next[semi['id'] as String] = (fin['id'] as String, 0);

    // Liga: dos fechas jugadas, la tercera por jugar.
    _tournament(
      'fc',
      'andina',
      'Liga EA FC Bogotá',
      'ea_sports_fc',
      'round_robin',
      'in_progress',
      'co',
      6,
      -7,
      ['demo_jugador', 'arepa_rush', 'mamba_co', 'pixelmona', 'Tormenta', 'quinchia'],
      rules: 'Partidos de 6 minutos por tiempo. Gana 3 puntos, empata 1.',
      checkedIn: 6,
    );
    _match('fc', 'R1-1', 'league', 1, 1, 'demo_jugador', 'arepa_rush', score: [3, 1]);
    _match('fc', 'R1-2', 'league', 1, 2, 'mamba_co', 'pixelmona', score: [2, 2])['winner_id'] = null;
    _match('fc', 'R1-3', 'league', 1, 3, 'Tormenta', 'quinchia', score: [0, 1]);
    _match('fc', 'R2-1', 'league', 2, 1, 'demo_jugador', 'mamba_co', score: [1, 1])['winner_id'] = null;
    _match('fc', 'R2-2', 'league', 2, 2, 'arepa_rush', 'Tormenta', score: [2, 0]);
    _match('fc', 'R2-3', 'league', 2, 3, 'pixelmona', 'quinchia', score: [1, 3]);
    _match('fc', 'R3-1', 'league', 3, 1, 'demo_jugador', 'pixelmona', status: 'ready', reported: [false, false]);
    _match('fc', 'R3-2', 'league', 3, 2, 'arepa_rush', 'quinchia', status: 'ready', reported: [false, false]);
    _match('fc', 'R3-3', 'league', 3, 3, 'mamba_co', 'Tormenta', status: 'reported', reported: [true, false]);
    // La tabla tal como la entrega el motor con esos resultados (3 puntos por victoria, 1 por empate).
    Map<String, dynamic> row(int rank, String h, int w, int d, int l, int f, int a) => {
      'rank': rank,
      'user_id': h == 'demo_jugador' ? meId : _player(h),
      'handle': h,
      'played': w + d + l,
      'wins': w,
      'draws': d,
      'losses': l,
      'points': 3 * w + d,
      'score_for': f,
      'score_against': a,
      'score_diff': f - a,
    };
    _standings['fc'] = [
      row(1, 'quinchia', 2, 0, 0, 4, 1),
      row(2, 'demo_jugador', 1, 1, 0, 4, 2),
      row(3, 'arepa_rush', 1, 0, 1, 3, 3),
      row(4, 'mamba_co', 0, 2, 0, 3, 3),
      row(5, 'pixelmona', 0, 1, 1, 3, 5),
      row(6, 'Tormenta', 0, 0, 2, 0, 3),
    ];

    // Check-in abierto: inscrito, falta confirmar.
    _tournament(
      'rocket',
      'andina',
      'Rocket League LATAM Open',
      'rocket_league',
      'double_elimination',
      'check_in',
      'latam',
      16,
      1,
      ['nova_cali', 'ParceroAim', 'kRaken.mde', 'luzbel', 'tinto_frio', 'zorro_andino', 'demo_jugador'],
      checkedIn: 6,
    );

    // Inscripciones abiertas: todavía no está inscrito.
    _tournament(
      'sf6',
      'caribe',
      'Street Fighter 6 Barranquilla',
      'street_fighter_6',
      'single_elimination',
      'registration',
      'co',
      16,
      9,
      ['nova_cali', 'ParceroAim', 'kRaken.mde', 'luzbel', 'tinto_frio'],
      rules: 'Mejor de 3 rounds; la final, mejor de 5.',
    );

    // Terminado: perdió la final.
    _tournament(
      'cs2',
      'andina',
      'CS2 Duelos de Navidad',
      'counter_strike_2',
      'single_elimination',
      'completed',
      'latam',
      4,
      -20,
      ['demo_jugador', 'bichota.gg', 'luzbel', 'Tormenta'],
      checkedIn: 4,
    );
    _match('cs2', 'W1-1', 'winners', 1, 1, 'demo_jugador', 'bichota.gg', score: [16, 12]);
    _match('cs2', 'W1-2', 'winners', 1, 2, 'luzbel', 'Tormenta', score: [13, 16]);
    _match('cs2', 'W2-1', 'winners', 2, 1, 'demo_jugador', 'Tormenta', score: [13, 16]);
  }
}
