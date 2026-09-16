import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:verclaim_app/data/demo_api_client.dart';
import 'package:verclaim_app/data/demo_seed.dart';
import 'package:verclaim_app/screens/kept_screen.dart';

import '../support/harness.dart';

void main() {
  testWidgets('the made-up census is marked as made up, on the row and in a banner',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 8000));
    await tester.pumpWidget(harness(KeptScreen(client: DemoApiClient(), revision: 0)));
    await tester.pumpAndSettle();

    expect(find.text('SAMPLE'), findsNWidgets(2));
    expect(find.textContaining('Its repository does not exist'), findsOneWidget);
    expect(find.byKey(Key('kept-$demoReference')), findsOneWidget);
  });

  testWidgets('opening one shows its rows, with what each does not settle',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 20000));
    await tester.pumpWidget(harness(KeptScreen(client: DemoApiClient(), revision: 0)));
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(Key('kept-$demoReference')));
    await tester.pumpAndSettle();

    expect(find.textContaining('Taken on'), findsOneWidget);
    expect(find.text('What this row does not settle'), findsWidgets);
    expect(find.text('conflict'), findsWidgets);
  });
}
