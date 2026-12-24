import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/problem.dart';
import '../../l10n/app_localizations.dart';
import '../../models/tournament.dart';
import '../../providers.dart';
import '../../theme.dart';
import '../../widgets/states.dart';
import 'labels.dart';
import 'providers.dart';

class TournamentScreen extends ConsumerStatefulWidget {
  const TournamentScreen({super.key, required this.id});

  final String id;

  @override
  ConsumerState<TournamentScreen> createState() => _TournamentScreenState();
}

class _TournamentScreenState extends ConsumerState<TournamentScreen> {
  bool _busy = false;

  Future<void> _run(PlayerAction action) async {
    final t = L10n.of(context);
    if (action == PlayerAction.withdraw) {
      final ok = await showDialog<bool>(
        context: context,
        builder: (c) => AlertDialog(
          content: Text(t.confirmWithdraw),
          actions: [
            TextButton(onPressed: () => Navigator.pop(c, false), child: Text(t.cancel)),
            TextButton(onPressed: () => Navigator.pop(c, true), child: Text(t.confirm)),
          ],
        ),
      );
      if (ok != true) return;
    }
    setState(() => _busy = true);
    final api = ref.read(apiProvider);
    final base = '/v1/tournaments/${widget.id}';
    try {
      switch (action) {
        case PlayerAction.register:
          await api.post('$base/registrations');
        case PlayerAction.withdraw:
          await api.delete('$base/registrations/me');
        case PlayerAction.checkIn:
          await api.post('$base/check-in');
      }
    } on ApiException catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(e.isNetwork ? t.networkError : e.message)));
      }
    } finally {
      ref.invalidate(tournamentProvider(widget.id));
      ref.invalidate(registrationsProvider(widget.id));
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = L10n.of(context);
    final tour = ref.watch(tournamentProvider(widget.id));
    final regs = ref.watch(registrationsProvider(widget.id));
    final auth = ref.watch(authProvider);
    final myId = auth is SignedIn ? auth.me.id : null;

    return Scaffold(
      appBar: AppBar(title: Text(tour.value?.name ?? '')),
      body: tour.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(error: e, onRetry: () => ref.invalidate(tournamentProvider(widget.id))),
        data: (tour) {
          final list = regs.value ?? const <Registration>[];
          final mine = list.where((r) => r.userId == myId).firstOrNull;
          final actions = actionsFor(tour, mine);
          return RefreshIndicator(
            onRefresh: () => Future.wait([
              ref.refresh(registrationsProvider(widget.id).future),
              ref.refresh(tournamentProvider(widget.id).future),
            ]),
            child: ListView(
              padding: const EdgeInsets.all(16),
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text(t.by(tour.orgName), style: const TextStyle(color: Palette.muted)),
                    ),
                    StatusChip(statusName(t, tour.status), color: statusColor(tour.status)),
                  ],
                ),
                const SizedBox(height: 16),
                _Fact(label: gameName(t, tour.game), value: formatName(t, tour.format)),
                _Fact(label: t.startsAt, value: formatDate(context, tour.startsAt)),
                _Fact(label: t.registeredPlayers, value: t.players(tour.registered, tour.maxPlayers)),
                const SizedBox(height: 16),
                if (mine != null)
                  Semantics(
                    liveRegion: true,
                    child: Text(
                      tour.status == 'check_in' ? (mine.checkedIn ? t.youCheckedIn : t.checkInPending) : t.youAreIn,
                      style: TextStyle(
                        color: mine.checkedIn || tour.status != 'check_in' ? Palette.accent : Palette.info,
                      ),
                    ),
                  )
                else if (tour.status == 'registration' && tour.full)
                  Text(t.full, style: const TextStyle(color: Palette.danger)),
                const SizedBox(height: 12),
                for (final a in actions)
                  Padding(
                    padding: const EdgeInsets.only(bottom: 8),
                    child: a == PlayerAction.withdraw
                        ? OutlinedButton(onPressed: _busy ? null : () => _run(a), child: Text(t.withdrawAction))
                        : FilledButton(
                            onPressed: _busy ? null : () => _run(a),
                            child: Text(a == PlayerAction.register ? t.registerAction : t.checkInAction),
                          ),
                  ),
                if (tour.status == 'in_progress' || tour.status == 'completed')
                  OutlinedButton.icon(
                    onPressed: () => context.push('/tournaments/${tour.id}/matches?format=${tour.format}'),
                    icon: const Icon(Icons.sports_esports),
                    label: Text(t.viewMatches),
                  ),
                const SizedBox(height: 16),
                Text(t.rules, style: Theme.of(context).textTheme.titleSmall),
                const SizedBox(height: 4),
                Text(tour.rules.isEmpty ? t.noRules : tour.rules, style: const TextStyle(color: Palette.muted)),
                const SizedBox(height: 24),
                Text(t.registeredPlayers, style: Theme.of(context).textTheme.titleSmall),
                for (final r in list)
                  ListTile(
                    contentPadding: EdgeInsets.zero,
                    title: Text(r.handle),
                    trailing: r.checkedIn
                        ? const Icon(Icons.check, color: Palette.accent, semanticLabel: 'check-in')
                        : null,
                  ),
              ],
            ),
          );
        },
      ),
    );
  }
}

class _Fact extends StatelessWidget {
  const _Fact({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 4),
    child: Row(
      children: [
        Expanded(
          child: Text(label, style: const TextStyle(color: Palette.muted)),
        ),
        Text(value),
      ],
    ),
  );
}
