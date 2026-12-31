import 'package:clutch_mobile/models/match.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import 'support/fake_api.dart';

void main() {
  group('Match.canReport', () {
    Match m(String status, {List<bool> reported = const [false, false]}) =>
        Match.fromJson(match('m', status: status, reported: reported));

    test('solo quien juega, con la partida lista o esperando al rival', () {
      expect(m('ready').canReport('u1'), isTrue);
      expect(m('reported', reported: [true, false]).canReport('u1'), isTrue, reason: 'puede corregir su reporte');
      expect(m('ready').canReport('alguien'), isFalse);
      expect(m('ready').canReport(null), isFalse);
      for (final s in ['pending', 'disputed', 'completed', 'void']) {
        expect(m(s).canReport('u1'), isFalse, reason: s);
      }
      expect(m('ready').sideOf('u-rex'), 1);
    });
  });

  Future<FakeApi> openMatches(WidgetTester tester, {String format = 'single_elimination'}) async {
    final api = FakeApi()..tournaments['t1'] = {...tournament('t1', status: 'in_progress'), 'format': format};
    api.matches['t1'] = [
      match('m1', handles: ['nova', 'rex']),
      match('m2', handles: ['zed', 'kai'], status: 'completed', score: {'score_a': 2, 'score_b': 1}),
      match('m3', code: 'W1-3', handles: ['ana', null], status: 'completed'),
    ];
    await tester.pumpWidget(api.app());
    await tester.pumpAndSettle();
    await tester.tap(find.text('Copa t1'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Ver partidas'));
    await tester.pumpAndSettle();
    return api;
  }

  testWidgets('reports the score in A-B order and waits for the opponent', (tester) async {
    final api = await openMatches(tester);
    expect(find.text('Tu partida'), findsOneWidget);
    expect(
      find.text('Llave de ganadores · Ronda 1'),
      findsOneWidget,
      reason: 'un encabezado por ronda, no por partida',
    );
    expect(find.text('zed  2 – 1  kai'), findsOneWidget);
    expect(find.byKey(const Key('match-m3')), findsNothing, reason: 'los byes no se muestran');

    final mine = find.byKey(const Key('my-m1'));
    await tester.tap(find.descendant(of: mine, matching: find.widgetWithText(FilledButton, 'Reportar resultado')));
    await tester.pumpAndSettle();
    expect(find.text('Resultado de W1-1'), findsOneWidget);
    await tester.tap(find.text('Enviar'));
    await tester.pumpAndSettle();
    expect(find.text('Escribe un número de 0 a 999'), findsNWidgets(2), reason: 'sin marcador no se envía');

    await tester.enterText(find.widgetWithText(TextFormField, 'Puntos de nova'), '2');
    await tester.enterText(find.widgetWithText(TextFormField, 'Puntos de rex'), '0');
    await tester.tap(find.text('Enviar'));
    await tester.pumpAndSettle();
    final sent = api.requests.lastWhere((r) => r.url.path == '/v1/matches/m1/report');
    expect(sent.body, '{"score_a":2,"score_b":0}');
    expect(
      find.descendant(of: mine, matching: find.text('Reportaste; falta tu rival. Si coinciden, la partida termina.')),
      findsOneWidget,
    );
  });

  testWidgets('a mismatch goes to the organizer', (tester) async {
    final api = await openMatches(tester);
    api.opponentReport['m1'] = {'score_a': 0, 'score_b': 2};
    await tester.tap(find.descendant(of: find.byKey(const Key('my-m1')), matching: find.byType(FilledButton)));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextFormField, 'Puntos de nova'), '2');
    await tester.enterText(find.widgetWithText(TextFormField, 'Puntos de rex'), '0');
    await tester.tap(find.text('Enviar'));
    await tester.pumpAndSettle();
    final mine = find.byKey(const Key('my-m1'));
    expect(
      find.descendant(of: mine, matching: find.text('Los reportes no coinciden: decide la organización.')),
      findsOneWidget,
    );
    expect(find.widgetWithText(FilledButton, 'Reportar resultado'), findsNothing);
  });

  testWidgets('leagues show the standings table', (tester) async {
    final api = await openMatches(tester, format: 'round_robin');
    api.standings['t1'] = [
      {
        'rank': 1,
        'user_id': 'u1',
        'handle': 'nova',
        'played': 2,
        'wins': 2,
        'draws': 0,
        'losses': 0,
        'points': 6,
        'score_for': 4,
        'score_against': 1,
        'score_diff': 3,
      },
    ];
    await tester.tap(find.widgetWithText(Tab, 'Tabla'));
    await tester.pumpAndSettle();
    final table = find.byType(DataTable);
    expect(find.descendant(of: table, matching: find.text('nova')), findsOneWidget);
    expect(find.descendant(of: table, matching: find.text('6')), findsOneWidget);
    expect(find.textContaining('Pts puntos'), findsOneWidget);
  });
}
