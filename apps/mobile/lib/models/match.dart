/// Un cupo de la partida: un jugador, o vacío para siempre (bye).
class Slot {
  const Slot({this.userId, this.handle, required this.empty});

  factory Slot.fromJson(Map<String, dynamic> j) =>
      Slot(userId: j['user_id'] as String?, handle: j['handle'] as String?, empty: j['empty'] as bool? ?? false);

  final String? userId;
  final String? handle;
  final bool empty;
}

class Score {
  const Score(this.a, this.b);

  final int a;
  final int b;

  Map<String, dynamic> toJson() => {'score_a': a, 'score_b': b};
}

/// Partida tal como la publica la API (services/api/openapi.yaml, Match).
class Match {
  const Match({
    required this.id,
    required this.code,
    required this.stage,
    required this.round,
    required this.status,
    required this.bye,
    required this.slots,
    required this.reported,
    this.score,
    this.winnerId,
  });

  factory Match.fromJson(Map<String, dynamic> j) {
    final s = j['score'] as Map<String, dynamic>?;
    return Match(
      id: j['id'] as String,
      code: j['code'] as String,
      stage: j['stage'] as String,
      round: j['round'] as int,
      status: j['status'] as String,
      bye: j['bye'] as bool,
      slots: [for (final x in j['players'] as List<dynamic>) Slot.fromJson(x as Map<String, dynamic>)],
      reported: [for (final x in j['reported'] as List<dynamic>) x as bool],
      score: s == null ? null : Score(s['score_a'] as int, s['score_b'] as int),
      winnerId: j['winner_id'] as String?,
    );
  }

  final String id;
  final String code;
  final String stage;
  final int round;
  final String status;
  final bool bye;
  final List<Slot> slots;
  final List<bool> reported;
  final Score? score;
  final String? winnerId;

  /// Cupo del usuario en la partida (0 = A, 1 = B), o null si no juega.
  int? sideOf(String? userId) {
    if (userId == null) return null;
    for (var i = 0; i < slots.length; i++) {
      if (slots[i].userId == userId) return i;
    }
    return null;
  }

  /// Puede reportar el marcador: juega, la partida está lista o a la espera
  /// del rival. Puede cambiar su reporte mientras el rival no reporte; en
  /// disputa decide la organización (domain/bracket.go).
  bool canReport(String? userId) => sideOf(userId) != null && (status == 'ready' || status == 'reported');
}

class StandingRow {
  const StandingRow({
    required this.rank,
    required this.handle,
    required this.played,
    required this.wins,
    required this.draws,
    required this.losses,
    required this.points,
    required this.diff,
  });

  factory StandingRow.fromJson(Map<String, dynamic> j) => StandingRow(
    rank: j['rank'] as int,
    handle: j['handle'] as String,
    played: j['played'] as int,
    wins: j['wins'] as int,
    draws: j['draws'] as int,
    losses: j['losses'] as int,
    points: j['points'] as int,
    diff: j['score_diff'] as int,
  );

  final int rank;
  final String handle;
  final int played;
  final int wins;
  final int draws;
  final int losses;
  final int points;
  final int diff;
}
