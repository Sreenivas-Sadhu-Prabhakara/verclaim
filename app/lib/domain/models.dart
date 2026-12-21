/// The types the whole interface is written against.
///
/// They mirror backend/domain: the same five kinds, the same four severity
/// levels, the same relations and the same undecided reasons. The mirror is the
/// one deliberate duplication in this app, and app/test/data/seed_parity_test.
/// dart holds it to the Go side field by field.
library;

/// Where a catalogue row's current values came from.
enum Source {
  /// Still exactly as this app shipped it. The reference seed may update it.
  seed,

  /// Somebody has written to it. The reference seed must never touch it again.
  user;

  static Source parse(String raw) => raw == 'seed' ? Source.seed : Source.user;

  String get wire => name;

  /// Whether the row still carries the shipped values.
  bool get isDefault => this == Source.seed;
}

/// The runtime a declaration is about.
enum Ecosystem {
  node('node', 'Node.js'),
  python('python', 'Python'),
  go('go', 'Go'),
  unknown('', 'an ecosystem this app does not know');

  const Ecosystem(this.wire, this.label);
  final String wire;
  final String label;

  static Ecosystem parse(String raw) => Ecosystem.values.firstWhere(
        (e) => e.wire == raw && e != Ecosystem.unknown,
        orElse: () => Ecosystem.unknown,
      );

  bool get known => this != Ecosystem.unknown;
}

/// Every ecosystem, in report order.
const List<Ecosystem> allEcosystems = <Ecosystem>[
  Ecosystem.node,
  Ecosystem.python,
  Ecosystem.go,
];

/// What a declaration asserts. It is the reason this app can be run across a
/// whole repository without inventing contradictions.
enum Kind {
  devPin('dev-pin', 'dev pin', Class.concrete),
  consumerClaim('consumer-claim', 'consumer claim', Class.floor),
  buildFact('build-fact', 'build fact', Class.concrete),
  languageMinimum('language-minimum', 'language minimum', Class.floor),
  toolchainPin('toolchain-pin', 'toolchain pin', Class.tool),
  unknown('', 'kind this app does not know', Class.unknown);

  const Kind(this.wire, this.label, this.comparisonClass);
  final String wire;
  final String label;
  final Class comparisonClass;

  static Kind parse(String raw) => Kind.values.firstWhere(
        (k) => k.wire == raw && k != Kind.unknown,
        orElse: () => Kind.unknown,
      );

  bool get known => this != Kind.unknown;
}

/// Every kind, in the order the catalogue screen lists them.
const List<Kind> allKinds = <Kind>[
  Kind.devPin,
  Kind.buildFact,
  Kind.consumerClaim,
  Kind.languageMinimum,
  Kind.toolchainPin,
];

/// The comparison class a kind belongs to. Two assertions are compared only
/// through a relation their two classes define.
enum Class {
  concrete('concrete'),
  floor('floor'),
  tool('tool'),
  unknown('unknown');

  const Class(this.wire);
  final String wire;
}

/// How much a census row costs the reader. Four levels, and the level that
/// fires most rarely is level 1.
enum Severity {
  contradiction(1, 'cannot both hold', 'conflict'),
  drift(2, 'disagrees with the anchor', 'drift'),
  undecided(3, 'not resolvable from the files', 'undecided'),
  agreed(4, 'agrees with the anchor', 'agreed'),
  outside(0, 'outside the four-level scale', 'other');

  const Severity(this.level, this.label, this.short);
  final int level;
  final String label;
  final String short;

  static Severity parse(int level) => Severity.values.firstWhere(
        (s) => s.level == level,
        orElse: () => Severity.outside,
      );
}

/// The four levels, most serious first.
const List<Severity> allSeverities = <Severity>[
  Severity.contradiction,
  Severity.drift,
  Severity.undecided,
  Severity.agreed,
];

/// How one census row stands to its group's anchor.
enum Relation {
  anchor('anchor', 'the anchor for this group', Severity.agreed),
  agrees('agrees', 'the same versions as the anchor', Severity.agreed),
  admits('admits', 'a range the anchor falls inside', Severity.agreed),
  differs('differs', 'overlaps the anchor without matching it', Severity.drift),
  excludes('excludes', 'shares no version with the anchor', Severity.contradiction),
  undecided('undecided', 'no version could be read from this site', Severity.undecided),
  unanchored('unanchored', 'nothing in this group could be resolved to compare it with',
      Severity.undecided);

  const Relation(this.wire, this.label, this.severity);
  final String wire;
  final String label;
  final Severity severity;

  static Relation parse(String raw) => Relation.values.firstWhere(
        (r) => r.wire == raw,
        orElse: () => Relation.undecided,
      );
}

/// Why a site's value could not be resolved. Printing the reason is the point.
enum UndecidedReason {
  none('', ''),
  expression('ci-expression', 'a CI expression, resolved only when the workflow runs'),
  floatingTag('floating-tag', 'a name that moves, so it is not a version'),
  untagged('untagged-image',
      'an image with no tag, so the version is whatever the registry serves'),
  digest('digest-pinned', 'pinned by digest, which names bytes and not a version'),
  variable('variable', 'a variable, resolved somewhere this app cannot see'),
  indirect('points-elsewhere', 'points at another file instead of carrying a version'),
  unreadable('unreadable', "a form this app's version grammar does not cover");

  const UndecidedReason(this.wire, this.label);
  final String wire;
  final String label;

  static UndecidedReason parse(String raw) => UndecidedReason.values.firstWhere(
        (r) => r.wire == raw,
        orElse: () => UndecidedReason.unreadable,
      );
}

/// Every reason, in report order.
const List<UndecidedReason> allUndecidedReasons = <UndecidedReason>[
  UndecidedReason.expression,
  UndecidedReason.floatingTag,
  UndecidedReason.untagged,
  UndecidedReason.digest,
  UndecidedReason.variable,
  UndecidedReason.indirect,
  UndecidedReason.unreadable,
];

/// The marker that says a saved census is made up.
///
/// db/seed/demo.sql gives every census it inserts this prefix, and the
/// interface shows a SAMPLE marker on any census whose reference carries it.
/// backend/domain declares the same string, and scripts/verify.sh fails if the
/// two disagree.
const String sampleReferencePrefix = 'DEMO-';

/// The tool name a go.mod toolchain line pins.
const String toolGoToolchain = 'go-toolchain';

/// One row of the catalogue: one place a repository can declare a version.
class Site {
  const Site({
    required this.code,
    required this.ecosystem,
    required this.kind,
    required this.title,
    required this.locator,
    required this.leavesOpen,
    required this.anchorRank,
    required this.active,
    required this.source,
    this.recognised = true,
  });

  final String code;
  final Ecosystem ecosystem;
  final Kind kind;
  final String title;
  final String locator;
  final String leavesOpen;
  final int anchorRank;
  final bool active;
  final Source source;
  final bool recognised;

  Class get comparisonClass => kind.comparisonClass;

  Site copyWith({
    Ecosystem? ecosystem,
    Kind? kind,
    String? title,
    String? locator,
    String? leavesOpen,
    int? anchorRank,
    bool? active,
    Source? source,
  }) =>
      Site(
        code: code,
        ecosystem: ecosystem ?? this.ecosystem,
        kind: kind ?? this.kind,
        title: title ?? this.title,
        locator: locator ?? this.locator,
        leavesOpen: leavesOpen ?? this.leavesOpen,
        anchorRank: anchorRank ?? this.anchorRank,
        active: active ?? this.active,
        source: source ?? this.source,
        recognised: (ecosystem ?? this.ecosystem).known && (kind ?? this.kind).known,
      );

  static Site fromJson(Map<String, dynamic> json) {
    final ecosystem = Ecosystem.parse('${json['ecosystem'] ?? ''}');
    final kind = Kind.parse('${json['kind'] ?? ''}');
    return Site(
      code: '${json['code'] ?? ''}',
      ecosystem: ecosystem,
      kind: kind,
      title: '${json['title'] ?? ''}',
      locator: '${json['locator'] ?? ''}',
      leavesOpen: '${json['leavesOpen'] ?? ''}',
      anchorRank: (json['anchorRank'] as num?)?.toInt() ?? 0,
      active: json['active'] == true,
      source: Source.parse('${json['source'] ?? 'user'}'),
      recognised: json['recognised'] == true,
    );
  }
}

/// An edit to one catalogue entry.
class SiteUpdate {
  const SiteUpdate({
    required this.ecosystem,
    required this.kind,
    required this.title,
    required this.locator,
    required this.leavesOpen,
    required this.anchorRank,
  });

  final Ecosystem ecosystem;
  final Kind kind;
  final String title;
  final String locator;
  final String leavesOpen;
  final int anchorRank;

  Map<String, dynamic> toJson() => <String, dynamic>{
        'ecosystem': ecosystem.wire,
        'kind': kind.wire,
        'title': title,
        'locator': locator,
        'leavesOpen': leavesOpen,
        'anchorRank': anchorRank,
      };
}

/// One operational default.
class Setting {
  const Setting({
    required this.key,
    required this.label,
    required this.unit,
    required this.valueInt,
    required this.source,
  });

  final String key;
  final String label;
  final String unit;
  final int valueInt;
  final Source source;

  Setting copyWith({int? valueInt, Source? source}) => Setting(
        key: key,
        label: label,
        unit: unit,
        valueInt: valueInt ?? this.valueInt,
        source: source ?? this.source,
      );

  static Setting fromJson(Map<String, dynamic> json) => Setting(
        key: '${json['key'] ?? ''}',
        label: '${json['label'] ?? ''}',
        unit: '${json['unit'] ?? ''}',
        valueInt: (json['valueInt'] as num?)?.toInt() ?? 0,
        source: Source.parse('${json['source'] ?? 'user'}'),
      );
}

/// Setting keys, and the round numbers used when a row is missing.
const String settingMaxFileBytes = 'max_file_bytes';
const String settingMaxFiles = 'max_files_per_census';
const String settingMaxRows = 'max_rows_per_census';
const String settingExcerptChars = 'excerpt_chars';

const int defaultMaxFileBytes = 400000;
const int defaultMaxFiles = 400;
const int defaultMaxRows = 500;
const int defaultExcerptChars = 120;

/// The largest bundle this app accepts.
const int maxBundleChars = 4000000;

/// The four figures the census uses, resolved from the stored rows.
class CensusSettings {
  const CensusSettings({
    this.maxFileBytes = defaultMaxFileBytes,
    this.maxFiles = defaultMaxFiles,
    this.maxRows = defaultMaxRows,
    this.excerptChars = defaultExcerptChars,
  });

  final int maxFileBytes;
  final int maxFiles;
  final int maxRows;
  final int excerptChars;

  /// Unknown keys are ignored and a missing or non-positive value falls back to
  /// the constant, so a database that has not been seeded still produces a
  /// census rather than an error.
  static CensusSettings from(List<Setting> settings) {
    var fileBytes = defaultMaxFileBytes;
    var files = defaultMaxFiles;
    var rows = defaultMaxRows;
    var excerpt = defaultExcerptChars;
    for (final s in settings) {
      if (s.valueInt <= 0) {
        continue;
      }
      switch (s.key) {
        case settingMaxFileBytes:
          fileBytes = s.valueInt;
        case settingMaxFiles:
          files = s.valueInt;
        case settingMaxRows:
          rows = s.valueInt;
        case settingExcerptChars:
          excerpt = s.valueInt;
      }
    }
    return CensusSettings(
      maxFileBytes: fileBytes,
      maxFiles: files,
      maxRows: rows,
      excerptChars: excerpt,
    );
  }
}

/// One place a declaration was found.
class Occurrence {
  const Occurrence({required this.path, required this.line, required this.locator});

  final String path;
  final int line;
  final String locator;

  @override
  String toString() => '$path:$line';

  @override
  bool operator ==(Object other) =>
      other is Occurrence && other.path == path && other.line == line && other.locator == locator;

  @override
  int get hashCode => Object.hash(path, line, locator);

  static Occurrence fromJson(Map<String, dynamic> json) => Occurrence(
        path: '${json['path'] ?? ''}',
        line: (json['line'] as num?)?.toInt() ?? 0,
        locator: '${json['locator'] ?? ''}',
      );
}

/// One line of the census: one assertion, however many files make it.
class CensusRow {
  const CensusRow({
    required this.rowNo,
    required this.siteCode,
    required this.ecosystem,
    required this.kind,
    required this.tool,
    required this.group,
    required this.rawValue,
    required this.normalised,
    required this.severity,
    required this.relation,
    required this.undecidedReason,
    required this.fileCount,
    required this.siteTitle,
    required this.leavesOpen,
    required this.note,
    required this.occurrences,
  });

  final int rowNo;
  final String siteCode;
  final Ecosystem ecosystem;
  final Kind kind;
  final String tool;
  final String group;
  final String rawValue;

  /// The resolved version set, rendered. Empty for an undecided row, because
  /// there is nothing to render and printing a guess would be the defect this
  /// app exists to avoid.
  final String normalised;
  final Severity severity;
  final Relation relation;
  final UndecidedReason undecidedReason;
  final int fileCount;
  final String siteTitle;
  final String leavesOpen;
  final String note;
  final List<Occurrence> occurrences;

  Occurrence get at => occurrences.isEmpty
      ? const Occurrence(path: '', line: 0, locator: '')
      : occurrences.first;

  static CensusRow fromJson(Map<String, dynamic> json) => CensusRow(
        rowNo: (json['rowNo'] as num?)?.toInt() ?? 0,
        siteCode: '${json['siteCode'] ?? ''}',
        ecosystem: Ecosystem.parse('${json['ecosystem'] ?? ''}'),
        kind: Kind.parse('${json['kind'] ?? ''}'),
        tool: '${json['tool'] ?? ''}',
        group: '${json['group'] ?? ''}',
        rawValue: '${json['rawValue'] ?? ''}',
        normalised: '${json['normalised'] ?? ''}',
        severity: Severity.parse((json['severity'] as num?)?.toInt() ?? 0),
        relation: Relation.parse('${json['relation'] ?? ''}'),
        undecidedReason: '${json['undecidedReason'] ?? ''}'.isEmpty
            ? UndecidedReason.none
            : UndecidedReason.parse('${json['undecidedReason']}'),
        fileCount: (json['fileCount'] as num?)?.toInt() ?? 0,
        siteTitle: '${json['siteTitle'] ?? ''}',
        leavesOpen: '${json['leavesOpen'] ?? ''}',
        note: '${json['note'] ?? ''}',
        occurrences: ((json['occurrences'] as List<dynamic>?) ?? <dynamic>[])
            .map((o) => Occurrence.fromJson(o as Map<String, dynamic>))
            .toList(growable: false),
      );
}

/// The one line per ecosystem that says whether anything actually executes what
/// the repository declares it supports.
class Coverage {
  const Coverage({
    required this.ecosystem,
    required this.buildFactSites,
    required this.resolved,
    required this.inside,
    required this.floorCount,
    required this.floorText,
    required this.text,
  });

  final Ecosystem ecosystem;
  final int buildFactSites;
  final int resolved;
  final int inside;
  final int floorCount;
  final String floorText;
  final String text;

  static Coverage fromJson(Map<String, dynamic> json) => Coverage(
        ecosystem: Ecosystem.parse('${json['ecosystem'] ?? ''}'),
        buildFactSites: (json['buildFactSites'] as num?)?.toInt() ?? 0,
        resolved: (json['resolved'] as num?)?.toInt() ?? 0,
        inside: (json['inside'] as num?)?.toInt() ?? 0,
        floorCount: (json['floorCount'] as num?)?.toInt() ?? 0,
        floorText: '${json['floorText'] ?? ''}',
        text: '${json['text'] ?? ''}',
      );
}

/// One comparison group's anchor.
class AnchorNote {
  const AnchorNote({
    required this.group,
    required this.ecosystem,
    required this.siteCode,
    required this.normalised,
    required this.kind,
    required this.path,
    required this.line,
  });

  final String group;
  final Ecosystem ecosystem;
  final String siteCode;
  final String normalised;
  final Kind kind;
  final String path;
  final int line;

  static AnchorNote fromJson(Map<String, dynamic> json) => AnchorNote(
        group: '${json['group'] ?? ''}',
        ecosystem: Ecosystem.parse('${json['ecosystem'] ?? ''}'),
        siteCode: '${json['siteCode'] ?? ''}',
        normalised: '${json['normalised'] ?? ''}',
        kind: Kind.parse('${json['kind'] ?? ''}'),
        path: '${json['path'] ?? ''}',
        line: (json['line'] as num?)?.toInt() ?? 0,
      );
}

/// One undecided reason and how many rows carry it.
class ReasonCount {
  const ReasonCount({required this.reason, required this.count});

  final UndecidedReason reason;
  final int count;

  static ReasonCount fromJson(Map<String, dynamic> json) => ReasonCount(
        reason: UndecidedReason.parse('${json['reason'] ?? ''}'),
        count: (json['count'] as num?)?.toInt() ?? 0,
      );
}

/// Everything one run produced.
class Census {
  const Census({
    required this.rootLabel,
    required this.filesOffered,
    required this.filesRead,
    required this.filesTooLarge,
    required this.filesPartlyRead,
    required this.filesBeyondLimit,
    required this.sitesFound,
    required this.sitesWithoutCatalogueEntry,
    required this.sitesConsidered,
    required this.rows,
    required this.coverage,
    required this.anchors,
    required this.undecidedReasons,
    required this.truncated,
    required this.truncatedAt,
    required this.severitySummary,
    required this.text,
  });

  final String rootLabel;
  final int filesOffered;
  final int filesRead;
  final List<String> filesTooLarge;

  /// The paths whose shape was recognised but whose own syntax stopped the
  /// reader part-way -- a package.json that is not valid JSON. They are named
  /// for the same reason filesTooLarge are: whatever this census says about
  /// such a file is drawn from the part that parsed, and a reader who is not
  /// told that would read silence about the rest as an answer about the rest.
  final List<String> filesPartlyRead;
  final int filesBeyondLimit;
  final int sitesFound;
  final int sitesWithoutCatalogueEntry;
  final int sitesConsidered;
  final List<CensusRow> rows;
  final List<Coverage> coverage;
  final List<AnchorNote> anchors;
  final List<ReasonCount> undecidedReasons;
  final bool truncated;
  final int truncatedAt;
  final String severitySummary;
  final String text;

  /// A repository this app read nothing out of is a repository this app has
  /// said nothing about. It is a neutral state, not a clean bill.
  bool get nothingDeclared => rows.isEmpty;

  int countAt(Severity s) => rows.where((r) => r.severity == s).length;

  static Census fromJson(Map<String, dynamic> json) => Census(
        rootLabel: '${json['rootLabel'] ?? ''}',
        filesOffered: (json['filesOffered'] as num?)?.toInt() ?? 0,
        filesRead: (json['filesRead'] as num?)?.toInt() ?? 0,
        filesTooLarge: ((json['filesTooLarge'] as List<dynamic>?) ?? <dynamic>[])
            .map((p) => '$p')
            .toList(growable: false),
        filesPartlyRead: ((json['filesPartlyRead'] as List<dynamic>?) ?? <dynamic>[])
            .map((p) => '$p')
            .toList(growable: false),
        filesBeyondLimit: (json['filesBeyondLimit'] as num?)?.toInt() ?? 0,
        sitesFound: (json['sitesFound'] as num?)?.toInt() ?? 0,
        sitesWithoutCatalogueEntry:
            (json['sitesWithoutCatalogueEntry'] as num?)?.toInt() ?? 0,
        sitesConsidered: (json['sitesConsidered'] as num?)?.toInt() ?? 0,
        rows: ((json['rows'] as List<dynamic>?) ?? <dynamic>[])
            .map((r) => CensusRow.fromJson(r as Map<String, dynamic>))
            .toList(growable: false),
        coverage: ((json['coverage'] as List<dynamic>?) ?? <dynamic>[])
            .map((c) => Coverage.fromJson(c as Map<String, dynamic>))
            .toList(growable: false),
        anchors: ((json['anchors'] as List<dynamic>?) ?? <dynamic>[])
            .map((a) => AnchorNote.fromJson(a as Map<String, dynamic>))
            .toList(growable: false),
        undecidedReasons: ((json['undecidedReasons'] as List<dynamic>?) ?? <dynamic>[])
            .map((r) => ReasonCount.fromJson(r as Map<String, dynamic>))
            .toList(growable: false),
        truncated: json['truncated'] == true,
        truncatedAt: (json['truncatedAt'] as num?)?.toInt() ?? 0,
        severitySummary: '${json['severitySummary'] ?? ''}',
        text: '${json['text'] ?? ''}',
      );
}

/// A census that was kept.
class SavedCensus {
  const SavedCensus({
    required this.id,
    required this.reference,
    required this.title,
    required this.rootLabel,
    required this.takenOn,
    required this.bundle,
    required this.fileCount,
    required this.rowCount,
    required this.contradictionCount,
    required this.driftCount,
    required this.undecidedCount,
    required this.source,
    required this.rows,
  });

  final int id;
  final String reference;
  final String title;
  final String rootLabel;
  final String takenOn;
  final String bundle;
  final int fileCount;
  final int rowCount;
  final int contradictionCount;
  final int driftCount;
  final int undecidedCount;
  final Source source;
  final List<CensusRow> rows;

  /// Whether this census is one of the made-up ones.
  bool get isSample => reference.toUpperCase().startsWith(sampleReferencePrefix);

  static SavedCensus fromJson(Map<String, dynamic> json) => SavedCensus(
        id: (json['id'] as num?)?.toInt() ?? 0,
        reference: '${json['reference'] ?? ''}',
        title: '${json['title'] ?? ''}',
        rootLabel: '${json['rootLabel'] ?? ''}',
        takenOn: '${json['takenOn'] ?? ''}',
        bundle: '${json['bundle'] ?? ''}',
        fileCount: (json['fileCount'] as num?)?.toInt() ?? 0,
        rowCount: (json['rowCount'] as num?)?.toInt() ?? 0,
        contradictionCount: (json['contradictionCount'] as num?)?.toInt() ?? 0,
        driftCount: (json['driftCount'] as num?)?.toInt() ?? 0,
        undecidedCount: (json['undecidedCount'] as num?)?.toInt() ?? 0,
        source: Source.parse('${json['source'] ?? 'user'}'),
        rows: ((json['rows'] as List<dynamic>?) ?? <dynamic>[])
            .map((r) => CensusRow.fromJson(r as Map<String, dynamic>))
            .toList(growable: false),
      );
}

/// A census somebody asked to keep.
class CensusDraft {
  const CensusDraft({
    required this.reference,
    required this.title,
    required this.rootLabel,
    required this.takenOn,
    required this.bundle,
  });

  final String reference;
  final String title;
  final String rootLabel;
  final String takenOn;
  final String bundle;

  Map<String, dynamic> toJson() => <String, dynamic>{
        'reference': reference,
        'title': title,
        'rootLabel': rootLabel,
        'takenOn': takenOn,
        'bundle': bundle,
      };
}
