import 'package:material_ui/material_ui.dart';

import '../core/problem.dart';
import '../l10n/app_localizations.dart';
import '../theme.dart';

/// Error con botón para reintentar; distingue la falta de red.
class ErrorView extends StatelessWidget {
  const ErrorView({super.key, required this.error, required this.onRetry});

  final Object error;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final t = L10n.of(context);
    final e = error;
    final message = e is ApiException ? (e.isNetwork ? t.networkError : e.message) : t.networkError;
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              message,
              textAlign: TextAlign.center,
              style: const TextStyle(color: Palette.danger),
            ),
            const SizedBox(height: 16),
            OutlinedButton(onPressed: onRetry, child: Text(t.retry)),
          ],
        ),
      ),
    );
  }
}

class StatusChip extends StatelessWidget {
  const StatusChip(this.label, {super.key, this.color = Palette.muted});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
    decoration: BoxDecoration(border: Border.all(color: color)),
    child: Text(label.toUpperCase(), style: TextStyle(color: color, fontSize: 11, letterSpacing: 1)),
  );
}

Color statusColor(String status) => switch (status) {
  'registration' || 'check_in' => Palette.info,
  'in_progress' => Palette.accent,
  'cancelled' => Palette.danger,
  _ => Palette.muted,
};
