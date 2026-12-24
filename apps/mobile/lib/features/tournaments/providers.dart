import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../models/match.dart';
import '../../models/tournament.dart';
import '../../providers.dart';

/// Torneos públicos, opcionalmente filtrados por juego.
final tournamentsProvider = FutureProvider.autoDispose.family<List<Tournament>, String?>((ref, game) async {
  final list = await ref.read(apiProvider).get('/v1/tournaments', query: {'game': ?game}) as List<dynamic>;
  return [for (final j in list) Tournament.fromJson(j as Map<String, dynamic>)];
});

final tournamentProvider = FutureProvider.autoDispose.family<Tournament, String>((ref, id) async {
  return Tournament.fromJson(await ref.read(apiProvider).get('/v1/tournaments/$id') as Map<String, dynamic>);
});

final registrationsProvider = FutureProvider.autoDispose.family<List<Registration>, String>((ref, id) async {
  final list = await ref.read(apiProvider).get('/v1/tournaments/$id/registrations') as List<dynamic>;
  return [for (final j in list) Registration.fromJson(j as Map<String, dynamic>)];
});

final matchesProvider = FutureProvider.autoDispose.family<List<Match>, String>((ref, id) async {
  final list = await ref.read(apiProvider).get('/v1/tournaments/$id/matches') as List<dynamic>;
  return [for (final j in list) Match.fromJson(j as Map<String, dynamic>)];
});

final standingsProvider = FutureProvider.autoDispose.family<List<StandingRow>, String>((ref, id) async {
  final list = await ref.read(apiProvider).get('/v1/tournaments/$id/standings') as List<dynamic>;
  return [for (final j in list) StandingRow.fromJson(j as Map<String, dynamic>)];
});
