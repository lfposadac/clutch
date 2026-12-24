/// Respuesta de /v1/auth/login, /register y /refresh (schema Session).
class Session {
  const Session({required this.accessToken, required this.refreshToken, required this.expiresAt});

  factory Session.fromJson(Map<String, dynamic> j) => Session(
    accessToken: j['access_token'] as String,
    refreshToken: j['refresh_token'] as String,
    expiresAt: DateTime.parse(j['expires_at'] as String),
  );

  /// Campos que el modelo lee; la prueba de contrato los compara con openapi.yaml.
  static const fields = ['access_token', 'refresh_token', 'expires_at'];

  final String accessToken;
  final String refreshToken;
  final DateTime expiresAt;
}

/// Respuesta de /v1/me (schema User).
class Me {
  const Me({required this.id, required this.handle, required this.email});

  factory Me.fromJson(Map<String, dynamic> j) =>
      Me(id: j['id'] as String, handle: j['handle'] as String, email: j['email'] as String);

  static const fields = ['id', 'handle', 'email'];

  final String id;
  final String handle;
  final String email;
}
