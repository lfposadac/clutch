import 'dart:math';

import 'package:clutch_mobile/theme.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Contraste WCAG AA de la paleta: texto 4,5:1, bordes de controles 3:1.
double ratio(Color a, Color b) {
  double lum(Color c) {
    double ch(double v) => v <= 0.03928 ? v / 12.92 : pow((v + 0.055) / 1.055, 2.4).toDouble();
    return 0.2126 * ch(c.r) + 0.7152 * ch(c.g) + 0.0722 * ch(c.b);
  }

  final (hi, lo) = lum(a) > lum(b) ? (lum(a), lum(b)) : (lum(b), lum(a));
  return (hi + 0.05) / (lo + 0.05);
}

void main() {
  final text = {
    'text/bg': (Palette.text, Palette.bg),
    'text/surface': (Palette.text, Palette.surface),
    'muted/bg': (Palette.muted, Palette.bg),
    'muted/surface': (Palette.muted, Palette.surface),
    'accent/bg': (Palette.accent, Palette.bg),
    'accentInk/accent': (Palette.accentInk, Palette.accent),
    'danger/surface': (Palette.danger, Palette.surface),
    'info/surface': (Palette.info, Palette.surface),
  };
  text.forEach((name, pair) => test('$name ≥ 4.5', () => expect(ratio(pair.$1, pair.$2), greaterThanOrEqualTo(4.5))));
  test('control borders ≥ 3', () {
    expect(ratio(Palette.control, Palette.bg), greaterThanOrEqualTo(3));
    expect(ratio(Palette.control, Palette.surface), greaterThanOrEqualTo(3));
  });
}
