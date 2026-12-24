import 'package:clutch_mobile/models/tournament.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import 'support/fake_api.dart';

void main() {
  group('actionsFor', () {
    Tournament t(String status, {int registered = 0}) =>
        Tournament.fromJson(tournament('x', status: status, registered: registered));
    const out = Registration(userId: 'u1', handle: 'nova', checkedIn: false);
    const done = Registration(userId: 'u1', handle: 'nova', checkedIn: true);

    test('by tournament status and registration', () {
      expect(actionsFor(t('registration'), null), [PlayerAction.register]);
      expect(actionsFor(t('registration', registered: 8), null), isEmpty, reason: 'cupo lleno');
      expect(actionsFor(t('registration'), out), [PlayerAction.withdraw]);
      expect(actionsFor(t('check_in'), null), isEmpty, reason: 'ya no se inscribe nadie');
      expect(actionsFor(t('check_in'), out), [PlayerAction.checkIn, PlayerAction.withdraw]);
      expect(actionsFor(t('check_in'), done), [PlayerAction.withdraw]);
      for (final s in ['draft', 'in_progress', 'completed', 'cancelled']) {
        expect(actionsFor(t(s), out), isEmpty, reason: s);
      }
    });
  });

  testWidgets('lists, filters, signs up, checks in and withdraws', (tester) async {
    final api = FakeApi()
      ..tournaments['t1'] = tournament('t1')
      ..tournaments['t2'] = tournament('t2', game: 'free_fire');
    await tester.pumpWidget(api.app());
    await tester.pumpAndSettle();

    expect(find.text('Copa t1'), findsOneWidget);
    expect(find.text('Copa t2'), findsOneWidget);

    await tester.ensureVisible(find.widgetWithText(ChoiceChip, 'Free Fire'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(ChoiceChip, 'Free Fire'));
    await tester.pumpAndSettle();
    expect(find.text('Copa t1'), findsNothing);
    expect(api.requests.last.url.queryParameters, {'game': 'free_fire'});

    await tester.ensureVisible(find.widgetWithText(ChoiceChip, 'Todos'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(ChoiceChip, 'Todos'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Copa t1'));
    await tester.pumpAndSettle();
    expect(find.text('Organiza Liga Antioquia'), findsOneWidget);
    expect(find.text('0/8 jugadores'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, 'Inscribirme'));
    await tester.pumpAndSettle();
    expect(find.text('Estás inscrito'), findsOneWidget);
    expect(find.text('1/8 jugadores'), findsOneWidget);
    expect(find.text('nova'), findsOneWidget);

    // El organizador abre el check-in.
    api.tournaments['t1']!['status'] = 'check_in';
    await tester.fling(find.byType(ListView).last, const Offset(0, 400), 1000);
    await tester.pumpAndSettle();
    expect(find.text('Falta tu check-in: sin él no juegas'), findsOneWidget);

    await tester.tap(find.widgetWithText(FilledButton, 'Hacer check-in'));
    await tester.pumpAndSettle();
    expect(find.text('Check-in hecho: juegas cuando arranque'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, 'Hacer check-in'), findsNothing);

    await tester.tap(find.widgetWithText(OutlinedButton, 'Retirarme'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Sí, retirarme'));
    await tester.pumpAndSettle();
    expect(find.text('0/8 jugadores'), findsOneWidget);
    expect(find.widgetWithText(OutlinedButton, 'Retirarme'), findsNothing);
  });

  testWidgets('shows API errors without leaving the screen', (tester) async {
    final api = FakeApi()..tournaments['t1'] = tournament('t1', status: 'check_in');
    api.registrations['t1'] = [
      {'user_id': 'u1', 'handle': 'nova', 'checked_in': false, 'registered_at': '2026-12-24T00:00:00Z'},
    ];
    await tester.pumpWidget(api.app());
    await tester.pumpAndSettle();
    await tester.tap(find.text('Copa t1'));
    await tester.pumpAndSettle();

    api.tournaments['t1']!['status'] = 'registration'; // cambió mientras miraba
    await tester.tap(find.widgetWithText(FilledButton, 'Hacer check-in'));
    await tester.pumpAndSettle();
    expect(find.text('El check-in no está abierto'), findsOneWidget);
    expect(find.text('Estás inscrito'), findsOneWidget, reason: 'la pantalla se actualiza con el estado real');
  });
}
