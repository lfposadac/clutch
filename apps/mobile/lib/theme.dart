import 'package:material_ui/material_ui.dart';

/// Misma paleta que la consola web (apps/web/src/styles.css): oscuro, plano,
/// sin degradados ni esquinas redondeadas. Contraste AA probado en
/// test/contrast_test.dart.
abstract final class Palette {
  static const bg = Color(0xFF0B0D10);
  static const surface = Color(0xFF14171C);
  static const line = Color(0xFF2A2F38);
  static const control = Color(0xFF6B7482);
  static const text = Color(0xFFE8EAED);
  static const muted = Color(0xFFA3ACB8);
  static const accent = Color(0xFFC8F031);
  static const accentInk = Color(0xFF0B0D10);
  static const danger = Color(0xFFFF7A7A);
  static const info = Color(0xFF6CC7FF);
}

ThemeData clutchTheme() {
  const shape = RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(2)));
  final scheme = const ColorScheme.dark(
    primary: Palette.accent,
    onPrimary: Palette.accentInk,
    secondary: Palette.info,
    surface: Palette.surface,
    onSurface: Palette.text,
    error: Palette.danger,
    outline: Palette.control,
  );
  OutlineInputBorder border(Color c) => OutlineInputBorder(
    borderRadius: BorderRadius.circular(2),
    borderSide: BorderSide(color: c),
  );
  return ThemeData(
    colorScheme: scheme,
    scaffoldBackgroundColor: Palette.bg,
    appBarTheme: const AppBarTheme(backgroundColor: Palette.surface, foregroundColor: Palette.text, elevation: 0),
    cardTheme: const CardThemeData(color: Palette.surface, shape: shape, elevation: 0, margin: EdgeInsets.zero),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(shape: shape, minimumSize: const Size(64, 48)),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        shape: shape,
        minimumSize: const Size(64, 48),
        side: const BorderSide(color: Palette.control),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      border: border(Palette.control),
      enabledBorder: border(Palette.control),
      focusedBorder: border(Palette.accent),
      errorBorder: border(Palette.danger),
      helperMaxLines: 2,
      errorMaxLines: 3,
    ),
    dividerTheme: const DividerThemeData(color: Palette.line),
  );
}
