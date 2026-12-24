/// Torneo (schema Tournament).
class Tournament {
  const Tournament({
    required this.id,
    required this.orgName,
    required this.name,
    required this.game,
    required this.format,
    required this.status,
    required this.region,
    required this.rules,
    required this.maxPlayers,
    required this.registered,
    required this.startsAt,
  });

  factory Tournament.fromJson(Map<String, dynamic> j) => Tournament(
    id: j['id'] as String,
    orgName: j['org_name'] as String,
    name: j['name'] as String,
    game: j['game'] as String,
    format: j['format'] as String,
    status: j['status'] as String,
    region: j['region'] as String,
    rules: j['rules'] as String,
    maxPlayers: j['max_players'] as int,
    registered: j['registered'] as int,
    startsAt: DateTime.parse(j['starts_at'] as String).toLocal(),
  );

  static const fields = [
    'id',
    'org_name',
    'name',
    'game',
    'format',
    'status',
    'region',
    'rules',
    'max_players',
    'registered',
    'starts_at', //
  ];

  final String id;
  final String orgName;
  final String name;
  final String game;
  final String format;
  final String status;
  final String region;
  final String rules;
  final int maxPlayers;
  final int registered;
  final DateTime startsAt;

  bool get full => registered >= maxPlayers;
}

/// Inscripción (schema Registration): alias y check-in, nunca correos.
class Registration {
  const Registration({required this.userId, required this.handle, required this.checkedIn});

  factory Registration.fromJson(Map<String, dynamic> j) =>
      Registration(userId: j['user_id'] as String, handle: j['handle'] as String, checkedIn: j['checked_in'] as bool);

  static const fields = ['user_id', 'handle', 'checked_in'];

  final String userId;
  final String handle;
  final bool checkedIn;
}

/// Lo que puede hacer el jugador con un torneo según su estado y su inscripción.
enum PlayerAction { register, withdraw, checkIn }

List<PlayerAction> actionsFor(Tournament t, Registration? mine) {
  switch (t.status) {
    case 'registration':
      return mine == null ? [if (!t.full) PlayerAction.register] : [PlayerAction.withdraw];
    case 'check_in':
      if (mine == null) return const [];
      return [if (!mine.checkedIn) PlayerAction.checkIn, PlayerAction.withdraw];
    default:
      return const [];
  }
}
