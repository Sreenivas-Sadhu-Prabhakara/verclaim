import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:verclaim_app/data/demo_api_client.dart';
import 'package:verclaim_app/main.dart';

import 'support/harness.dart';

/// The whole app, started the way the published page starts it.
void main() {
  testWidgets('it opens on the census screen and the three tabs are reachable',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 6000));
    await tester.pumpWidget(VerclaimApp(client: DemoApiClient()));
    await tester.pumpAndSettle();

    expect(find.text('Take a census'), findsWidgets);

    await tester.tap(find.text('Catalogue'));
    await tester.pumpAndSettle();
    expect(find.text('The catalogue'), findsOneWidget);

    await tester.tap(find.text('Kept'));
    await tester.pumpAndSettle();
    expect(find.text('Kept censuses'), findsOneWidget);

    await tester.tap(find.text('Take a census'));
    await tester.pumpAndSettle();
    expect(find.text('Take a census'), findsWidgets);
  });

  testWidgets('it renders in the dark palette too', (tester) async {
    useTallSurface(tester, size: const Size(1200, 6000));
    tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
    addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);

    await tester.pumpWidget(VerclaimApp(client: DemoApiClient()));
    await tester.pumpAndSettle();
    expect(find.text('Take a census'), findsWidgets);
  });

  testWidgets('editing the catalogue clears a census produced under the old one',
      (tester) async {
    // A table left on screen after the catalogue changed is a table this app
    // would no longer produce, sitting where a reader will read it as current.
    useTallSurface(tester, size: const Size(1200, 9000));
    await tester.pumpWidget(VerclaimApp(client: DemoApiClient()));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('bundle-field')),
      '==> .nvmrc <==\n22.9.0\n',
    );
    await tester.tap(find.byKey(const Key('census-button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('census-summary')), findsOneWidget);

    await tester.tap(find.text('Catalogue'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('active-NODE-NVMRC')));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Take a census'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('census-summary')), findsNothing);
  });
}
