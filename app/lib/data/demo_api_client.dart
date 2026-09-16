import '../domain/detect.dart';
import '../domain/evaluate.dart';
import '../domain/models.dart';
import 'api_client.dart';
import 'demo_seed.dart';
import 'reference_seed.dart';

/// The browser demonstration's service: the same catalogue, the same census,
/// the same validation, entirely in memory.
///
/// It exists because the published page has no Go binary behind it. Everything
/// above it is identical to the real app, so what a visitor sees here is what
/// the product does -- with two differences the page states plainly: nothing is
/// kept when the page is reloaded, and the census it starts with is made up.
class DemoApiClient implements ApiClient {
  DemoApiClient() {
    for (final s in referenceSites) {
      _sites[s.code] = s;
    }
    for (final s in referenceSettings) {
      _settings[s.key] = s;
    }
    _seedDemoCensus();
  }

  final Map<String, Site> _sites = <String, Site>{};
  final Map<String, Setting> _settings = <String, Setting>{};
  final Map<int, SavedCensus> _censuses = <int, SavedCensus>{};
  final Set<String> _references = <String>{};
  int _nextID = 1;

  void _seedDemoCensus() {
    final census = _run(demoRootLabel, demoBundle);
    _store(
      CensusDraft(
        reference: demoReference,
        title: demoTitle,
        rootLabel: demoRootLabel,
        takenOn: demoTakenOn,
        bundle: demoBundle,
      ),
      census,
    );
  }

  Census _run(String rootLabel, String bundle) {
    final files = parseBundle(bundle);
    final sites = _sites.values.toList()..sort((a, b) => a.code.compareTo(b.code));
    final settings = _settings.values.toList()..sort((a, b) => a.key.compareTo(b.key));
    return evaluate(files, rootLabel, sites, CensusSettings.from(settings));
  }

  SavedCensus _store(CensusDraft draft, Census census) {
    final id = _nextID++;
    final saved = SavedCensus(
      id: id,
      reference: draft.reference,
      title: draft.title,
      rootLabel: draft.rootLabel,
      takenOn: draft.takenOn,
      bundle: draft.bundle,
      fileCount: census.filesRead,
      rowCount: census.rows.length,
      contradictionCount: census.countAt(Severity.contradiction),
      driftCount: census.countAt(Severity.drift),
      undecidedCount: census.countAt(Severity.undecided),
      source: Source.user,
      rows: census.rows,
    );
    _censuses[id] = saved;
    _references.add(draft.reference.toUpperCase());
    return saved;
  }

  @override
  Future<List<Site>> listSites({bool includeRetired = false}) async {
    final out = _sites.values.where((s) => s.active || includeRetired).toList()
      ..sort((a, b) => a.code.compareTo(b.code));
    return out;
  }

  @override
  Future<Site> updateSite(String code, SiteUpdate update) async {
    final site = _sites[code];
    if (site == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    final errors = validateSiteUpdate(update);
    if (errors.isNotEmpty) {
      throw ApiException(400, errors);
    }
    final next = site.copyWith(
      ecosystem: update.ecosystem,
      kind: update.kind,
      title: update.title,
      locator: update.locator,
      leavesOpen: update.leavesOpen,
      anchorRank: update.anchorRank,
      source: Source.user,
    );
    _sites[code] = next;
    return next;
  }

  @override
  Future<Site> setSiteActive(String code, {required bool active}) async {
    final site = _sites[code];
    if (site == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    final next = site.copyWith(active: active, source: Source.user);
    _sites[code] = next;
    return next;
  }

  @override
  Future<List<Setting>> listSettings() async {
    final out = _settings.values.toList()..sort((a, b) => a.key.compareTo(b.key));
    return out;
  }

  @override
  Future<Setting> updateSetting(String key, int valueInt) async {
    final setting = _settings[key];
    if (setting == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    final errors = validateSettingValue(key, valueInt);
    if (errors.isNotEmpty) {
      throw ApiException(400, errors);
    }
    final next = setting.copyWith(valueInt: valueInt, source: Source.user);
    _settings[key] = next;
    return next;
  }

  @override
  Future<Census> census({required String rootLabel, required String bundle}) async {
    if (bundle.trim().isEmpty) {
      throw ApiException(400, <String, String>{'bundle': 'there is nothing to take a census of'});
    }
    if (bundle.length > maxBundleChars) {
      throw ApiException(400, <String, String>{
        'bundle': 'this app does not read a bundle longer than $maxBundleChars characters',
      });
    }
    try {
      return _run(rootLabel.trim().isEmpty ? '(pasted bundle)' : rootLabel.trim(), bundle);
    } on BundleException catch (e) {
      throw ApiException(400, <String, String>{'bundle': e.message});
    }
  }

  @override
  Future<List<SavedCensus>> listCensuses({int limit = 0}) async {
    final out = _censuses.values
        .map((c) => SavedCensus(
              id: c.id,
              reference: c.reference,
              title: c.title,
              rootLabel: c.rootLabel,
              takenOn: c.takenOn,
              bundle: c.bundle,
              fileCount: c.fileCount,
              rowCount: c.rowCount,
              contradictionCount: c.contradictionCount,
              driftCount: c.driftCount,
              undecidedCount: c.undecidedCount,
              source: c.source,
              rows: const <CensusRow>[],
            ))
        .toList()
      ..sort((a, b) => b.id.compareTo(a.id));
    if (limit > 0 && out.length > limit) {
      return out.sublist(0, limit);
    }
    return out;
  }

  @override
  Future<SavedCensus> getCensus(int id) async {
    final saved = _censuses[id];
    if (saved == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    return saved;
  }

  @override
  Future<SavedCensus> createCensus(CensusDraft draft) async {
    final errors = validateCensusDraft(draft);
    if (errors.isNotEmpty) {
      throw ApiException(400, errors);
    }
    if (_references.contains(draft.reference.trim().toUpperCase())) {
      throw ApiException(409, <String, String>{
        'reference': 'a saved census with this reference already exists',
      });
    }
    late final Census census;
    try {
      census = _run(draft.rootLabel.trim(), draft.bundle);
    } on BundleException catch (e) {
      throw ApiException(400, <String, String>{'bundle': e.message});
    }
    if (census.truncated) {
      throw ApiException(400, <String, String>{
        'bundle': 'this bundle produced more rows than the limit in the settings, so the '
            'table is not the whole one and saving it would be saving a part as if it were all',
      });
    }
    return _store(
      CensusDraft(
        reference: draft.reference.trim(),
        title: draft.title.trim(),
        rootLabel: draft.rootLabel.trim(),
        takenOn: draft.takenOn,
        bundle: draft.bundle,
      ),
      census,
    );
  }
}

/// The same checks backend/domain makes, so the demonstration refuses exactly
/// what the product refuses.
Map<String, String> validateSiteUpdate(SiteUpdate u) {
  final errors = <String, String>{};
  void add(String field, String message) => errors.putIfAbsent(field, () => message);
  if (!u.ecosystem.known) {
    add('ecosystem', 'the ecosystem must be node, python or go');
  }
  if (!u.kind.known) {
    add('kind',
        'the kind must be dev-pin, consumer-claim, build-fact, language-minimum or toolchain-pin');
  }
  final title = u.title.trim();
  if (title.isEmpty || title.runes.length > 120) {
    add('title', 'the title must be between 1 and 120 characters');
  }
  final locator = u.locator.trim();
  if (locator.isEmpty || locator.runes.length > 120) {
    add('locator', 'the locator must be between 1 and 120 characters');
  }
  final leaves = u.leavesOpen.trim();
  if (leaves.isEmpty || leaves.runes.length > 500) {
    add('leavesOpen', 'what the site does not settle must be between 1 and 500 characters');
  }
  if (u.anchorRank < 1 || u.anchorRank > 999) {
    add('anchorRank', 'the anchor rank must be between 1 and 999');
  }
  return errors;
}

/// The upper bounds are the column CHECKs restated, so the rejection names the
/// field.
Map<String, String> validateSettingValue(String key, int value) {
  final errors = <String, String>{};
  if (value <= 0) {
    return <String, String>{'valueInt': 'the value must be greater than zero'};
  }
  switch (key) {
    case settingMaxFileBytes:
      if (value > maxBundleChars) {
        errors['valueInt'] = 'this app does not read a file larger than the bundle it accepts';
      }
    case settingMaxFiles:
      if (value > 5000) {
        errors['valueInt'] = 'one census does not read more than 5000 files';
      }
    case settingMaxRows:
      if (value > 20000) {
        errors['valueInt'] = 'one census does not carry more than 20000 rows';
      }
    case settingExcerptChars:
      if (value > 2000) {
        errors['valueInt'] = 'an excerpt cannot be longer than 2000 characters';
      }
  }
  return errors;
}

/// The sample marker is reserved in both directions: a made-up census always
/// carries it, and a real one can never be given it.
Map<String, String> validateCensusDraft(CensusDraft draft) {
  final errors = <String, String>{};
  void add(String field, String message) => errors.putIfAbsent(field, () => message);

  final reference = draft.reference.trim();
  if (reference.isEmpty) {
    add('reference', 'a reference is needed so the census can be found again');
  } else if (reference.runes.length > 40) {
    add('reference', 'the reference must be 40 characters or fewer');
  } else if (reference.toUpperCase().startsWith(sampleReferencePrefix)) {
    add('reference',
        'a reference starting with $sampleReferencePrefix is reserved for the sample censuses, which are made up');
  }

  final title = draft.title.trim();
  if (title.isEmpty || title.runes.length > 120) {
    add('title', 'the title must be between 1 and 120 characters');
  }
  final root = draft.rootLabel.trim();
  if (root.isEmpty || root.runes.length > 200) {
    add('rootLabel', 'the name of what was read must be between 1 and 200 characters');
  }
  if (!RegExp(r'^\d{4}-\d{2}-\d{2}$').hasMatch(draft.takenOn)) {
    add('takenOn', 'the date the census was taken must be written YYYY-MM-DD');
  } else {
    final month = int.parse(draft.takenOn.substring(5, 7));
    final day = int.parse(draft.takenOn.substring(8, 10));
    if (month < 1 || month > 12 || day < 1 || day > 31) {
      add('takenOn', 'the date the census was taken is not a real date');
    }
  }
  if (draft.bundle.trim().isEmpty) {
    add('bundle', 'there is nothing to take a census of');
  } else if (draft.bundle.runes.length > maxBundleChars) {
    add('bundle', 'this app does not save a bundle longer than $maxBundleChars characters');
  }
  return errors;
}
