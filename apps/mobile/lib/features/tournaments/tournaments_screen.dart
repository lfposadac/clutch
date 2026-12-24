import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../l10n/app_localizations.dart';
import '../../theme.dart';
import '../../widgets/app_bar_actions.dart';
import '../../widgets/states.dart';
import 'labels.dart';
import 'providers.dart';

class TournamentsScreen extends ConsumerStatefulWidget {
  const TournamentsScreen({super.key});

  @override
  ConsumerState<TournamentsScreen> createState() => _TournamentsScreenState();
}

class _TournamentsScreenState extends ConsumerState<TournamentsScreen> {
  String? _game;

  @override
  Widget build(BuildContext context) {
    final t = L10n.of(context);
    final list = ref.watch(tournamentsProvider(_game));
    return Scaffold(
      appBar: AppBar(title: Text(t.tournaments), actions: const [LanguageButton(), LogoutButton()]),
      body: Column(
        children: [
          SizedBox(
            height: 56,
            // Pocos juegos: se construyen todos (una lista perezosa no crearía los
            // que quedan fuera de la pantalla y no se podrían enfocar con teclado).
            child: SingleChildScrollView(
              key: const Key('game-filter'),
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
              child: Row(
                children: [
                  for (final g in [null, ...gameNames.keys])
                    Padding(
                      padding: const EdgeInsets.only(right: 8),
                      child: ChoiceChip(
                        label: Text(g == null ? t.allGames : gameName(t, g)),
                        selected: _game == g,
                        onSelected: (_) => setState(() => _game = g),
                      ),
                    ),
                ],
              ),
            ),
          ),
          Expanded(
            child: RefreshIndicator(
              onRefresh: () => ref.refresh(tournamentsProvider(_game).future),
              child: list.when(
                loading: () => const Center(child: CircularProgressIndicator()),
                error: (e, _) => ErrorView(error: e, onRetry: () => ref.invalidate(tournamentsProvider(_game))),
                data: (items) => items.isEmpty
                    ? ListView(
                        children: [
                          Padding(
                            padding: const EdgeInsets.all(32),
                            child: Text(
                              t.noTournaments,
                              textAlign: TextAlign.center,
                              style: const TextStyle(color: Palette.muted),
                            ),
                          ),
                        ],
                      )
                    : ListView.separated(
                        padding: const EdgeInsets.all(12),
                        itemCount: items.length,
                        separatorBuilder: (_, _) => const SizedBox(height: 12),
                        itemBuilder: (context, i) {
                          final tour = items[i];
                          return Card(
                            child: InkWell(
                              onTap: () => context.push('/tournaments/${tour.id}'),
                              child: Padding(
                                padding: const EdgeInsets.all(16),
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  spacing: 6,
                                  children: [
                                    Row(
                                      children: [
                                        Expanded(
                                          child: Text(tour.name, style: Theme.of(context).textTheme.titleMedium),
                                        ),
                                        StatusChip(statusName(t, tour.status), color: statusColor(tour.status)),
                                      ],
                                    ),
                                    Text(
                                      '${gameName(t, tour.game)} · ${formatName(t, tour.format)}',
                                      style: const TextStyle(color: Palette.muted),
                                    ),
                                    Text(
                                      '${formatDate(context, tour.startsAt)} · ${t.players(tour.registered, tour.maxPlayers)}',
                                      style: const TextStyle(color: Palette.muted),
                                    ),
                                  ],
                                ),
                              ),
                            ),
                          );
                        },
                      ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
