import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:verclaim_app/data/demo_api_client.dart';
import 'package:verclaim_app/domain/detect.dart';
import 'package:verclaim_app/screens/catalogue_screen.dart';

import '../support/harness.dart';

void main() {
  testWidgets('it lists every catalogue entry with its provenance and what it '
      'does not settle', (tester) async {
    useTallSurface(tester, size: const Size(1200, 24000));
    var changes = 0;
    await tester.pumpWidget(harness(CatalogueScreen(
      client: DemoApiClient(),
      onChanged: () => changes++,
    )));
    await tester.pumpAndSettle();

    expect(find.text('The catalogue'), findsOneWidget);
    expect(find.byKey(Key('site-$siteNodeNvmrc')), findsOneWidget);
    expect(find.byKey(Key('site-$siteGoModToolchain')), findsOneWidget);
    // Nothing in this corpus is cited, and the chip says so on every row.
    expect(find.text('editable default, uncited'), findsWidgets);
    expect(find.text('What a row from here does not settle'), findsWidgets);
    expect(changes, 0);
  });

  testWidgets('retiring an entry marks it as the reader\'s own, permanently',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 24000));
    var changes = 0;
    await tester.pumpWidget(harness(CatalogueScreen(
      client: DemoApiClient(),
      onChanged: () => changes++,
    )));
    await tester.pumpAndSettle();

    expect(find.text('your own'), findsNothing);
    await tester.tap(find.byKey(Key('active-$siteNodeNvmrc')));
    await tester.pumpAndSettle();

    expect(find.text('your own'), findsOneWidget);
    expect(changes, 1);
  });

  testWidgets('changing an anchor rank is a write, and is marked as one',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 24000));
    var changes = 0;
    await tester.pumpWidget(harness(CatalogueScreen(
      client: DemoApiClient(),
      onChanged: () => changes++,
    )));
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(Key('rank-up-$siteNodeNvmrc')));
    await tester.pumpAndSettle();
    expect(find.text('your own'), findsOneWidget);
    expect(changes, 1);
  });

  testWidgets('the settings are shown as editable defaults with no source',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 24000));
    await tester.pumpWidget(harness(CatalogueScreen(
      client: DemoApiClient(),
      onChanged: () {},
    )));
    await tester.pumpAndSettle();

    expect(find.text('Settings'), findsOneWidget);
    expect(find.byKey(const Key('setting-max_rows_per_census')), findsOneWidget);
    expect(find.textContaining('drawn from nothing'), findsOneWidget);
  });
}
