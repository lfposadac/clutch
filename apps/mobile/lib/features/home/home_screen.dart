import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../l10n/app_localizations.dart';
import '../../providers.dart';

/// Pantalla de inicio: se convierte en la lista de torneos en el siguiente PR.
class HomeScreen extends ConsumerWidget {
  const HomeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final t = L10n.of(context);
    final auth = ref.watch(authProvider);
    return Scaffold(
      appBar: AppBar(title: Text(t.tournaments), actions: const [LanguageButton(), LogoutButton()]),
      body: Center(child: Text(auth is SignedIn ? t.hello(auth.me.handle) : t.loading)),
    );
  }
}

class LogoutButton extends ConsumerWidget {
  const LogoutButton({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) => IconButton(
    tooltip: L10n.of(context).logout,
    icon: const Icon(Icons.logout),
    onPressed: () => ref.read(authProvider.notifier).logout(),
  );
}

class LanguageButton extends ConsumerWidget {
  const LanguageButton({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final current = Localizations.localeOf(context).languageCode;
    return TextButton(
      onPressed: () => ref.read(localeProvider.notifier).set(Locale(current == 'es' ? 'en' : 'es')),
      child: Text(L10n.of(context).language),
    );
  }
}
