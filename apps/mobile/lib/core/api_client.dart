import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/session.dart';
import 'problem.dart';
import 'token_store.dart';

/// Cliente de la API de Clutch: pone el token, lo renueva con una sola
/// petición en vuelo (el refresh token es de un solo uso: reutilizarlo cierra
/// la sesión) y reintenta una vez ante un 401.
class ApiClient {
  ApiClient({
    required this.baseUri,
    required this.store,
    http.Client? httpClient,
    this.language = _defaultLanguage,
    this.timeout = const Duration(seconds: 15),
  }) : _http = httpClient ?? http.Client();

  final Uri baseUri;
  final RefreshStore store;
  final String Function() language;
  final Duration timeout;
  final http.Client _http;

  String? _access;
  DateTime? _expiresAt;
  Future<String?>? _inflight;

  /// Se llama cuando la sesión termina sin que el usuario la cierre (refresh
  /// rechazado): la app vuelve al inicio de sesión.
  void Function()? onSessionLost;

  static String _defaultLanguage() => 'es';

  Future<bool> hasSession() async => _access != null || await store.read() != null;

  Future<void> _save(Session s) async {
    _access = s.accessToken;
    _expiresAt = s.expiresAt;
    await store.write(s.refreshToken);
  }

  Future<void> login(String email, String password) async => _save(
    Session.fromJson(
      await _sendMap('POST', '/v1/auth/login', body: {'email': email, 'password': password}, auth: false),
    ),
  );

  Future<void> register(String email, String handle, String password) async => _save(
    Session.fromJson(
      await _sendMap(
        'POST',
        '/v1/auth/register',
        body: {'email': email, 'handle': handle, 'password': password},
        auth: false,
      ),
    ),
  );

  Future<void> logout() async {
    final token = await store.read();
    if (token != null) {
      try {
        await _send('POST', '/v1/auth/logout', body: {'refresh_token': token}, auth: false);
      } on ApiException {
        // La sesión se cierra en el teléfono aunque la API no responda.
      }
    }
    _access = null;
    await store.delete();
  }

  Future<Map<String, dynamic>> _sendMap(String method, String path, {Object? body, bool auth = true}) async =>
      (await _send(method, path, body: body, auth: auth)) as Map<String, dynamic>;

  Future<dynamic> get(String path, {Map<String, String>? query}) => _send('GET', path, query: query);
  Future<dynamic> post(String path, [Object? body]) => _send('POST', path, body: body);
  Future<dynamic> delete(String path) => _send('DELETE', path);

  String? _validAccess() =>
      _access != null && _expiresAt!.isAfter(DateTime.now().add(const Duration(seconds: 30))) ? _access : null;

  Future<String?> _renew() {
    return _inflight ??= () async {
      try {
        final token = await store.read();
        if (token == null) return null;
        final res = await _raw('POST', '/v1/auth/refresh', body: {'refresh_token': token});
        if (res.statusCode != 200) {
          _access = null;
          await store.delete();
          onSessionLost?.call();
          return null;
        }
        final s = Session.fromJson(jsonDecode(res.body) as Map<String, dynamic>);
        await _save(s);
        return s.accessToken;
      } finally {
        _inflight = null;
      }
    }();
  }

  Future<http.Response> _raw(
    String method,
    String path, {
    Object? body,
    Map<String, String>? query,
    String? token,
  }) async {
    final req = http.Request(method, baseUri.resolve(path).replace(queryParameters: query));
    req.headers['Accept'] = 'application/json';
    req.headers['Accept-Language'] = language();
    if (token != null) req.headers['Authorization'] = 'Bearer $token';
    if (body != null) {
      req.headers['Content-Type'] = 'application/json';
      req.body = jsonEncode(body);
    }
    try {
      return await http.Response.fromStream(await _http.send(req).timeout(timeout));
    } on TimeoutException {
      throw ApiException.network();
    } on http.ClientException {
      throw ApiException.network();
    }
  }

  Future<dynamic> _send(
    String method,
    String path, {
    Object? body,
    Map<String, String>? query,
    bool auth = true,
  }) async {
    var token = auth ? (_validAccess() ?? await _renew()) : null;
    var res = await _raw(method, path, body: body, query: query, token: token);
    if (res.statusCode == 401 && auth) {
      token = await _renew();
      if (token != null) res = await _raw(method, path, body: body, query: query, token: token);
    }
    if (res.statusCode >= 400) throw ApiException.fromBody(res.statusCode, res.body);
    return res.body.isEmpty ? null : jsonDecode(res.body);
  }
}
