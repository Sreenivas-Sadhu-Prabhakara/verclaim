import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:verclaim_app/data/demo_api_client.dart';
import 'package:verclaim_app/screens/census_screen.dart';

import '../support/harness.dart';

void main() {
  Widget screen() => harness(CensusScreen(
        client: DemoApiClient(),
        catalogueRevision: 0,
        onSaved: () {},
      ));

  testWidgets('it takes a census of a pasted bundle and anchors every row',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 9000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('bundle-field')),
      '==> .nvmrc <==\n20.11.1\n\n==> package.json <==\n{ "engines": { "node": ">=22" } }\n',
    );
    await tester.tap(find.byKey(const Key('census-button')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('census-summary')), findsOneWidget);
    expect(find.text('2 assertions in 2 files'), findsOneWidget);
    // The rare level, firing where it should.
    expect(find.text('conflict'), findsOneWidget);
    // Every row is anchored to a file and a line a reader can open.
    expect(find.textContaining('.nvmrc:1'), findsWidgets);
  });

  testWidgets('a bundle it cannot read is refused against the field, not in the abstract',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 6000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    await tester.enterText(find.byKey(const Key('bundle-field')), '20.11.1');
    await tester.tap(find.byKey(const Key('census-button')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('census-summary')), findsNothing);
    expect(find.textContaining('marker'), findsWidgets);
  });

  testWidgets('a bundle that declares nothing reads as neutral, never as clean',
      (tester) async {
    useTallSurface(tester, size: const Size(1200, 6000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('bundle-field')),
      '==> README.md <==\n# hello\n',
    );
    await tester.tap(find.byKey(const Key('census-button')));
    await tester.pumpAndSettle();

    expect(find.textContaining('No file here declares a version'), findsOneWidget);
    expect(find.textContaining('nothing here says your versions agree'), findsOneWidget);
  });

  testWidgets('the sample repository loads, and shows every level', (tester) async {
    useTallSurface(tester, size: const Size(1200, 14000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('sample-button')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('census-button')));
    await tester.pumpAndSettle();

    expect(find.text('conflict'), findsWidgets);
    expect(find.text('drift'), findsWidgets);
    expect(find.text('undecided'), findsWidgets);
    expect(find.text('agreed'), findsWidgets);
    // The undecided rows say why, and show no version.
    expect(find.textContaining('undecided: ci-expression'), findsOneWidget);
  });

  testWidgets('keeping a census under the sample marker is refused', (tester) async {
    useTallSurface(tester, size: const Size(1200, 14000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('bundle-field')),
      '==> .nvmrc <==\n22.9.0\n',
    );
    await tester.tap(find.byKey(const Key('census-button')));
    await tester.pumpAndSettle();

    await tester.enterText(find.byKey(const Key('reference-field')), 'DEMO-1');
    await tester.tap(find.byKey(const Key('save-button')));
    await tester.pumpAndSettle();

    expect(find.textContaining('reserved for the sample censuses'), findsWidgets);
  });
}
