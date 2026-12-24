import 'dart:convert';

/// Error de la API (RFC 9457) con los errores por campo.
class ApiException implements Exception {
  ApiException(this.status, this.message, [this.fields = const {}]);

  /// Interpreta el cuerpo de una respuesta fallida; si no es un problem+json,
  /// devuelve un error genérico con el código HTTP.
  factory ApiException.fromBody(int status, String body) {
    try {
      final json = jsonDecode(body);
      if (json is Map<String, dynamic> && json['title'] is String) {
        final fields = <String, String>{};
        for (final e in (json['errors'] as List<dynamic>? ?? const [])) {
          if (e is Map<String, dynamic> && e['field'] is String) {
            fields[e['field'] as String] = (e['message'] ?? '').toString();
          }
        }
        return ApiException(status, (json['detail'] ?? json['title']) as String, fields);
      }
    } on FormatException {
      // Cuerpo que no es JSON: cae al mensaje genérico.
    }
    return ApiException(status, 'HTTP $status');
  }

  /// Sin respuesta del servidor (red caída, DNS, tiempo agotado).
  factory ApiException.network() => ApiException(0, 'network');

  final int status;
  final String message;
  final Map<String, String> fields;

  bool get isNetwork => status == 0;

  @override
  String toString() => 'ApiException($status, $message)';
}
