import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Dónde vive el refresh token. El access token nunca se guarda: vive en
/// memoria y dura 15 minutos.
abstract interface class RefreshStore {
  Future<String?> read();
  Future<void> write(String token);
  Future<void> delete();
}

/// Keychain en iOS y Keystore en Android (vía EncryptedSharedPreferences).
class SecureRefreshStore implements RefreshStore {
  SecureRefreshStore([FlutterSecureStorage? storage]) : _storage = storage ?? const FlutterSecureStorage();

  static const _key = 'clutch.refresh';
  final FlutterSecureStorage _storage;

  @override
  Future<String?> read() => _storage.read(key: _key);

  @override
  Future<void> write(String token) => _storage.write(key: _key, value: token);

  @override
  Future<void> delete() => _storage.delete(key: _key);
}

class MemoryRefreshStore implements RefreshStore {
  String? token;

  @override
  Future<String?> read() async => token;

  @override
  Future<void> write(String t) async => token = t;

  @override
  Future<void> delete() async => token = null;
}
