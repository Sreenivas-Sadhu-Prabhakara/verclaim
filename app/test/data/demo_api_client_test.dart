import 'package:flutter_test/flutter_test.dart';
import 'package:verclaim_app/data/api_client.dart';
import 'package:verclaim_app/data/demo_api_client.dart';
import 'package:verclaim_app/data/demo_seed.dart';
import 'package:verclaim_app/domain/detect.dart';
import 'package:verclaim_app/domain/models.dart';

/// The demonstration's service refuses exactly what the product refuses. A page
/// that accepts something the real app rejects is a page showing a product that
/// does not exist.
void main() {
  test('it starts with the catalogue and the sample census', () async {
    final client = DemoApiClient();
    final sites = await client.listSites(includeRetired: true);
    expect(sites.length, allSiteCodes.length);
    for (final s in sites) {
      expect(s.source, Source.seed, reason: '${s.code} starts as a shipped default');
    }

    final kept = await client.listCensuses();
    expect(kept.length, 1);
    expect(kept.first.isSample, isTrue);
    expect(kept.first.reference, demoReference);
  });

  test('a write flips provenance, permanently', () async {
    final client = DemoApiClient();
    final updated = await client.setSiteActive(siteNodeNvmrc, active: false);
    expect(updated.active, isFalse);
    expect(updated.source, Source.user);

    final setting = await client.updateSetting(settingMaxRows, 77);
    expect(setting.valueInt, 77);
    expect(setting.source, Source.user);
  });

  test('it rejects a bundle with no marker, and says which field was wrong', () async {
    final client = DemoApiClient();
    await expectLater(
      () => client.census(rootLabel: 'x', bundle: '22.9.0'),
      throwsA(isA<ApiException>()
          .having((e) => e.forField('bundle'), 'bundle', isNotNull)),
    );
  });

  test('the sample marker is reserved for the made-up census', () async {
    final client = DemoApiClient();
    await expectLater(
      () => client.createCensus(const CensusDraft(
        reference: 'DEMO-9999',
        title: 'mine',
        rootLabel: 'mine',
        takenOn: '2026-02-11',
        bundle: '==> .nvmrc <==\n22.9.0\n',
      )),
      throwsA(isA<ApiException>()
          .having((e) => e.forField('reference'), 'reference', isNotNull)),
    );
  });

  test('a census somebody keeps is theirs, and the reference is taken after that',
      () async {
    final client = DemoApiClient();
    const draft = CensusDraft(
      reference: 'REPO-0001',
      title: 'mine',
      rootLabel: 'mine',
      takenOn: '2026-02-11',
      bundle: '==> .nvmrc <==\n22.9.0\n',
    );
    final saved = await client.createCensus(draft);
    expect(saved.isSample, isFalse);
    expect(saved.source, Source.user);
    expect(saved.rows, isNotEmpty);

    await expectLater(() => client.createCensus(draft), throwsA(isA<ApiException>()));

    final read = await client.getCensus(saved.id);
    expect(read.rows.length, saved.rows.length);
  });

  test('a date that is not a date is refused', () async {
    final client = DemoApiClient();
    await expectLater(
      () => client.createCensus(const CensusDraft(
        reference: 'REPO-0002',
        title: 'mine',
        rootLabel: 'mine',
        takenOn: '2026-13-01',
        bundle: '==> .nvmrc <==\n22.9.0\n',
      )),
      throwsA(isA<ApiException>()
          .having((e) => e.forField('takenOn'), 'takenOn', isNotNull)),
    );
  });

  test('retiring a catalogue entry stops its rows on the next census', () async {
    final client = DemoApiClient();
    const bundle = '==> .nvmrc <==\n22.9.0\n';
    final before = await client.census(rootLabel: 'x', bundle: bundle);
    expect(before.rows.length, 1);

    await client.setSiteActive(siteNodeNvmrc, active: false);
    final after = await client.census(rootLabel: 'x', bundle: bundle);
    expect(after.rows, isEmpty);
    expect(after.sitesWithoutCatalogueEntry, 1);
  });
}
