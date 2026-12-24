import 'package:material_ui/material_ui.dart';

import '../../l10n/app_localizations.dart';

/// Los juegos son marcas: se escriben igual en todos los idiomas, salvo "otro".
const gameNames = {
  'valorant': 'VALORANT',
  'league_of_legends': 'League of Legends',
  'counter_strike_2': 'Counter-Strike 2',
  'dota_2': 'Dota 2',
  'free_fire': 'Free Fire',
  'fortnite': 'Fortnite',
  'ea_sports_fc': 'EA SPORTS FC',
  'rocket_league': 'Rocket League',
  'street_fighter_6': 'Street Fighter 6',
};

String gameName(L10n t, String game) => gameNames[game] ?? t.otherGame;

String statusName(L10n t, String status) => switch (status) {
  'registration' => t.status_registration,
  'check_in' => t.status_check_in,
  'in_progress' => t.status_in_progress,
  'completed' => t.status_completed,
  'cancelled' => t.status_cancelled,
  _ => t.status_draft,
};

String formatName(L10n t, String format) => switch (format) {
  'double_elimination' => t.format_double_elimination,
  'round_robin' => t.format_round_robin,
  _ => t.format_single_elimination,
};

String formatDate(BuildContext context, DateTime d) {
  final m = MaterialLocalizations.of(context);
  return '${m.formatMediumDate(d)} · ${m.formatTimeOfDay(TimeOfDay.fromDateTime(d))}';
}
