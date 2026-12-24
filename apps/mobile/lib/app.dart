import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import 'features/auth/auth_screen.dart';
import 'features/tournaments/matches_screen.dart';
import 'features/tournaments/tournament_screen.dart';
import 'features/tournaments/tournaments_screen.dart';
import 'l10n/app_localizations.dart';
import 'providers.dart';
import 'theme.dart';

/// Avisa al router cuando cambia la sesión para que redirija.
class _AuthListenable extends ChangeNotifier {
  _AuthListenable(Ref ref) {
    ref.listen(authProvider, (_, _) => notifyListeners());
  }
}

final routerProvider = Provider<GoRouter>((ref) {
  return GoRouter(
    refreshListenable: _AuthListenable(ref),
    redirect: (context, state) {
      final auth = ref.read(authProvider);
      final atAuth = state.matchedLocation == '/login' || state.matchedLocation == '/register';
      return switch (auth) {
        AuthUnknown() => state.matchedLocation == '/splash' ? null : '/splash',
        SignedOut() => atAuth ? null : '/login',
        SignedIn() => (atAuth || state.matchedLocation == '/splash') ? '/' : null,
      };
    },
    routes: [
      GoRoute(
        path: '/splash',
        builder: (_, _) => const Scaffold(body: Center(child: CircularProgressIndicator())),
      ),
      GoRoute(path: '/login', builder: (_, _) => const AuthScreen(register: false)),
      GoRoute(path: '/register', builder: (_, _) => const AuthScreen(register: true)),
      GoRoute(path: '/', builder: (_, _) => const TournamentsScreen()),
      GoRoute(
        path: '/tournaments/:id',
        builder: (_, s) => TournamentScreen(id: s.pathParameters['id']!),
      ),
      GoRoute(
        path: '/tournaments/:id/matches',
        builder: (_, s) =>
            MatchesScreen(id: s.pathParameters['id']!, league: s.uri.queryParameters['format'] == 'round_robin'),
      ),
    ],
  );
});

class ClutchApp extends ConsumerWidget {
  const ClutchApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return MaterialApp.router(
      title: 'Clutch',
      theme: clutchTheme(),
      routerConfig: ref.watch(routerProvider),
      locale: ref.watch(localeProvider),
      supportedLocales: L10n.supportedLocales,
      localizationsDelegates: const [L10n.delegate, ...GlobalMaterialLocalizations.delegates],
    );
  }
}
