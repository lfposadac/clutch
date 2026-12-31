import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import 'core/api_client.dart';
import 'core/token_store.dart';
import 'demo/demo_api.dart';
import 'models/session.dart';

/// URL de la API: --dart-define=API_URL=https://... al compilar.
const apiUrl = String.fromEnvironment('API_URL', defaultValue: 'http://localhost:8080');

/// Demo pública (--dart-define=DEMO=true): la API corre dentro de la app con
/// datos ficticios y nada sale a la red.
const demoMode = bool.fromEnvironment('DEMO');

/// En una compilación de producción la API debe ir por https.
Uri apiBaseUri() {
  final uri = Uri.parse(apiUrl);
  if (kReleaseMode && uri.scheme != 'https') {
    throw StateError('API_URL debe usar https en producción');
  }
  return uri;
}

/// Idioma elegido; null sigue al del teléfono.
final localeProvider = NotifierProvider<LocaleNotifier, Locale?>(LocaleNotifier.new);

class LocaleNotifier extends Notifier<Locale?> {
  @override
  Locale? build() => null;

  void set(Locale? l) => state = l;
}

final apiProvider = Provider<ApiClient>((ref) {
  final client = ApiClient(
    baseUri: demoMode ? Uri.parse('https://demo.clutch.invalid') : apiBaseUri(),
    store: demoMode ? MemoryRefreshStore() : SecureRefreshStore(),
    httpClient: demoMode ? DemoApi().client : null,
    language: () => ref.read(localeProvider)?.languageCode ?? PlatformDispatcher.instance.locale.languageCode,
  );
  return client;
});

/// Estado de la sesión: null mientras se averigua, luego el usuario o fuera.
sealed class AuthState {
  const AuthState();
}

class AuthUnknown extends AuthState {
  const AuthUnknown();
}

class SignedOut extends AuthState {
  const SignedOut();
}

class SignedIn extends AuthState {
  const SignedIn(this.me);
  final Me me;
}

final authProvider = NotifierProvider<AuthController, AuthState>(AuthController.new);

class AuthController extends Notifier<AuthState> {
  ApiClient get _api => ref.read(apiProvider);

  @override
  AuthState build() {
    _api.onSessionLost = () => state = const SignedOut();
    Future.microtask(_restore);
    return const AuthUnknown();
  }

  Future<void> _restore() async {
    if (!await _api.hasSession()) {
      state = const SignedOut();
      return;
    }
    try {
      state = SignedIn(Me.fromJson(await _api.get('/v1/me') as Map<String, dynamic>));
    } catch (_) {
      // Sin red o sesión vencida: se vuelve a entrar.
      state = const SignedOut();
    }
  }

  Future<void> login(String email, String password) async {
    await _api.login(email, password);
    await _restore();
  }

  Future<void> register(String email, String handle, String password) async {
    await _api.register(email, handle, password);
    await _restore();
  }

  Future<void> logout() async {
    await _api.logout();
    state = const SignedOut();
  }
}
