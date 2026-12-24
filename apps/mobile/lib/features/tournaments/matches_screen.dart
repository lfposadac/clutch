import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/problem.dart';
import '../../l10n/app_localizations.dart';
import '../../models/match.dart';
import '../../providers.dart';
import '../../theme.dart';
import '../../widgets/states.dart';
import 'providers.dart';

String stageName(L10n t, String stage) => switch (stage) {
  'losers' => t.stage_losers,
  'grand_final' => t.stage_grand_final,
  'league' => t.stage_league,
  _ => t.stage_winners,
};

String matchStatusName(L10n t, String status) => switch (status) {
  'ready' => t.match_ready,
  'reported' => t.match_reported,
  'disputed' => t.match_disputed,
  'completed' => t.match_completed,
  'void' => t.match_void,
  _ => t.match_pending,
};

Color matchStatusColor(String status) => switch (status) {
  'ready' => Palette.info,
  'disputed' => Palette.danger,
  'completed' => Palette.accent,
  _ => Palette.muted,
};

/// Partidas del torneo en orden de juego; en una liga, también la tabla.
class MatchesScreen extends ConsumerWidget {
  const MatchesScreen({super.key, required this.id, required this.league});

  final String id;
  final bool league;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final t = L10n.of(context);
    final matches = ref.watch(matchesProvider(id));
    final auth = ref.watch(authProvider);
    final myId = auth is SignedIn ? auth.me.id : null;

    final Widget list = matches.when(
      loading: () => const Center(child: CircularProgressIndicator()),
      error: (e, _) => ErrorView(error: e, onRetry: () => ref.invalidate(matchesProvider(id))),
      data: (items) {
        final visible = items.where((m) => !m.bye && m.status != 'void').toList();
        final mine = visible.where((m) => m.sideOf(myId) != null && m.status != 'completed').toList();
        String? last;
        return RefreshIndicator(
          onRefresh: () => ref.refresh(matchesProvider(id).future),
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              if (visible.isEmpty) Text(t.noMatches, style: const TextStyle(color: Palette.muted)),
              if (mine.isNotEmpty) ...[
                Text(t.myMatch, style: Theme.of(context).textTheme.titleSmall),
                for (final m in mine) _MatchCard(match: m, myId: myId, tournamentId: id, highlight: true),
                const SizedBox(height: 16),
              ],
              for (final m in visible) ...[
                if ('${m.stage}/${m.round}' != last) ...[
                  Builder(
                    builder: (_) {
                      last = '${m.stage}/${m.round}';
                      return Padding(
                        padding: const EdgeInsets.only(top: 12, bottom: 4),
                        child: Text(
                          '${stageName(t, m.stage)} · ${t.roundN(m.round)}',
                          style: Theme.of(context).textTheme.titleSmall,
                        ),
                      );
                    },
                  ),
                ],
                _MatchCard(match: m, myId: myId, tournamentId: id),
              ],
            ],
          ),
        );
      },
    );

    if (!league) {
      return Scaffold(
        appBar: AppBar(title: Text(t.matches)),
        body: list,
      );
    }
    return DefaultTabController(
      length: 2,
      child: Scaffold(
        appBar: AppBar(
          title: Text(t.matches),
          bottom: TabBar(
            tabs: [
              Tab(text: t.matches),
              Tab(text: t.standings),
            ],
          ),
        ),
        body: TabBarView(
          children: [
            list,
            _Standings(id: id),
          ],
        ),
      ),
    );
  }
}

class _MatchCard extends ConsumerWidget {
  const _MatchCard({required this.match, required this.myId, required this.tournamentId, this.highlight = false});

  final Match match;
  final String? myId;
  final String tournamentId;
  final bool highlight;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final t = L10n.of(context);
    final m = match;
    final side = m.sideOf(myId);
    String name(int i) => m.slots[i].handle ?? (m.slots[i].empty ? t.bye : '?');
    final score = m.score;
    return Card(
      key: highlight ? Key('my-${m.id}') : Key('match-${m.id}'),
      shape: highlight
          ? const RoundedRectangleBorder(
              side: BorderSide(color: Palette.accent),
              borderRadius: BorderRadius.all(Radius.circular(2)),
            )
          : null,
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Text(m.code, style: const TextStyle(color: Palette.muted)),
                const Spacer(),
                StatusChip(matchStatusName(t, m.status), color: matchStatusColor(m.status)),
              ],
            ),
            const SizedBox(height: 8),
            Text(
              score == null ? '${name(0)} ${t.vs} ${name(1)}' : '${name(0)}  ${score.a} – ${score.b}  ${name(1)}',
              style: Theme.of(context).textTheme.titleMedium,
            ),
            if (side != null && m.status == 'reported' && m.reported[side])
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Text(t.waitingOpponent, style: const TextStyle(color: Palette.info)),
              ),
            if (side != null && m.status == 'disputed')
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Text(t.disputedNote, style: const TextStyle(color: Palette.danger)),
              ),
            if (m.canReport(myId))
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: FilledButton(
                  onPressed: () => _report(context, ref, m, name(0), name(1)),
                  child: Text(t.reportScore),
                ),
              ),
          ],
        ),
      ),
    );
  }

  Future<void> _report(BuildContext context, WidgetRef ref, Match m, String a, String b) async {
    final t = L10n.of(context);
    final score = await showDialog<Score>(
      context: context,
      builder: (_) => _ScoreDialog(code: m.code, a: a, b: b),
    );
    if (score == null) return;
    try {
      await ref.read(apiProvider).post('/v1/matches/${m.id}/report', score.toJson());
    } on ApiException catch (e) {
      if (context.mounted) {
        ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(e.isNetwork ? t.networkError : e.message)));
      }
    } finally {
      ref.invalidate(matchesProvider(tournamentId));
      ref.invalidate(standingsProvider(tournamentId));
    }
  }
}

/// El marcador se da en orden A-B: cada campo dice de quién son los puntos.
class _ScoreDialog extends StatefulWidget {
  const _ScoreDialog({required this.code, required this.a, required this.b});

  final String code;
  final String a;
  final String b;

  @override
  State<_ScoreDialog> createState() => _ScoreDialogState();
}

class _ScoreDialogState extends State<_ScoreDialog> {
  final _form = GlobalKey<FormState>();
  final _a = TextEditingController();
  final _b = TextEditingController();

  @override
  void dispose() {
    _a.dispose();
    _b.dispose();
    super.dispose();
  }

  String? _valid(String? v, L10n t) {
    final n = int.tryParse(v ?? '');
    return n == null || n < 0 || n > 999 ? t.invalidScore : null;
  }

  @override
  Widget build(BuildContext context) {
    final t = L10n.of(context);
    Widget field(TextEditingController c, String handle) => TextFormField(
      controller: c,
      decoration: InputDecoration(labelText: t.scoreOf(handle)),
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(3)],
      validator: (v) => _valid(v, t),
    );
    return AlertDialog(
      title: Text(t.reportTitle(widget.code)),
      content: Form(
        key: _form,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [field(_a, widget.a), const SizedBox(height: 8), field(_b, widget.b)],
        ),
      ),
      actions: [
        TextButton(onPressed: () => Navigator.pop(context), child: Text(t.cancel)),
        FilledButton(
          onPressed: () {
            if (_form.currentState!.validate()) {
              Navigator.pop(context, Score(int.parse(_a.text), int.parse(_b.text)));
            }
          },
          child: Text(t.send),
        ),
      ],
    );
  }
}

class _Standings extends ConsumerWidget {
  const _Standings({required this.id});

  final String id;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final t = L10n.of(context);
    final rows = ref.watch(standingsProvider(id));
    return rows.when(
      loading: () => const Center(child: CircularProgressIndicator()),
      error: (e, _) => ErrorView(error: e, onRetry: () => ref.invalidate(standingsProvider(id))),
      data: (rows) => ListView(
        padding: const EdgeInsets.all(16),
        children: [
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: DataTable(
              columnSpacing: 16,
              columns: [
                for (final c in [
                  t.col_rank,
                  t.col_player,
                  t.col_played,
                  t.col_wins,
                  t.col_draws,
                  t.col_losses,
                  t.col_points,
                  t.col_diff,
                ])
                  DataColumn(label: Text(c), numeric: c != t.col_player),
              ],
              rows: [
                for (final r in rows)
                  DataRow(
                    cells: [
                      for (final v in [
                        '${r.rank}',
                        r.handle,
                        '${r.played}',
                        '${r.wins}',
                        '${r.draws}',
                        '${r.losses}',
                        '${r.points}',
                        '${r.diff}',
                      ])
                        DataCell(Text(v)),
                    ],
                  ),
              ],
            ),
          ),
          const SizedBox(height: 8),
          Text(t.standingsLegend, style: const TextStyle(color: Palette.muted, fontSize: 12)),
        ],
      ),
    );
  }
}
