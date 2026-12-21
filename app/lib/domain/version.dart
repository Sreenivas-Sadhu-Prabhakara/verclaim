/// The version grammar, ported from backend/domain/version.go.
///
/// Every declaration this app reads is normalised into the same object: a set
/// of half-open intervals over three-part versions. Once two declarations are
/// sets, "do these agree", "does this one admit that one" and "can these both
/// hold" are set questions with exact answers.
///
/// This is one half of the one deliberate duplication in this app. The other
/// half is in Go, and app/test/data/seed_parity_test.dart holds the two to the
/// same answers on the same input.
library;

/// The version grammar one declaration is written in.
///
/// It exists because `>3.9` does not mean the same thing in a package.json as
/// it does in a pyproject.toml, and reading one with the other's rule is not a
/// rounding difference: it is the difference between a contradiction and an
/// agreement. npm rounds a partial version to the block it names, so `>18`
/// excludes every 18.x; PEP 440 compares against the version as written padded
/// with zeros, so `>3.9` excludes only 3.9.0 and admits 3.9.18. The detector
/// that read the file knows which grammar the text is in and carries it on the
/// RawSite; nothing here infers it from the value.
///
/// The default, and the one npm, Docker tags, .nvmrc, .tool-versions and
/// go.mod are read with: a version written to fewer than three parts names the
/// whole block it starts, and an operator applies to that block.
const String grammarBlock = '';

/// Python's specifier grammar, used for requires-python in pyproject.toml and
/// python_requires in setup.cfg. A comparison is against the written version
/// padded with zeros, `==3.9` is exactly 3.9.0 and `==3.9.*` is the block, and
/// an operator PEP 440 does not define -- npm's `^` and `~` -- is not read at
/// all rather than read as npm's.
const String grammarPep440 = 'pep440';

/// The version every open-ended interval ends at. It is a real value rather
/// than a flag so that every comparison below is an ordinary three-integer
/// comparison with no special case to forget.
const int unboundedMajor = 1 << 24;

/// A three-part version. The parts are whole numbers, never doubles: 1.10 is
/// above 1.9, and any representation that has to be told that is the wrong
/// representation.
class Version {
  const Version(this.major, [this.minor = 0, this.patch = 0]);

  final int major;
  final int minor;
  final int patch;

  static const Version zero = Version(0, 0, 0);
  static const Version unbounded = Version(unboundedMajor, 0, 0);

  int compareTo(Version other) {
    if (major != other.major) {
      return major.compareTo(other.major);
    }
    if (minor != other.minor) {
      return minor.compareTo(other.minor);
    }
    return patch.compareTo(other.patch);
  }

  bool operator <(Version other) => compareTo(other) < 0;

  @override
  bool operator ==(Object other) =>
      other is Version && other.major == major && other.minor == minor && other.patch == patch;

  @override
  int get hashCode => Object.hash(major, minor, patch);

  @override
  String toString() => major >= unboundedMajor ? '∞' : '$major.$minor.$patch';
}

/// The half-open interval [lo, hi).
class VersionRange {
  const VersionRange(this.lo, this.hi);

  final Version lo;
  final Version hi;

  bool get isEmpty => !(lo < hi);

  bool contains(Version v) => !(v < lo) && v < hi;

  @override
  bool operator ==(Object other) => other is VersionRange && other.lo == lo && other.hi == hi;

  @override
  int get hashCode => Object.hash(lo, hi);

  @override
  String toString() {
    if (isEmpty) {
      return '(nothing)';
    }
    if (lo == Version.zero && hi == Version.unbounded) {
      return 'any version';
    }
    if (hi == Version.unbounded) {
      return '>= $lo';
    }
    return '$lo up to $hi';
  }
}

/// A set of versions: a sorted list of disjoint, non-touching intervals.
class Spec {
  const Spec(this.ranges);

  final List<VersionRange> ranges;

  static const Spec empty = Spec(<VersionRange>[]);

  static Spec any() => const Spec(<VersionRange>[VersionRange(Version.zero, Version.unbounded)]);

  bool get isEmpty => ranges.isEmpty;

  bool equals(Spec other) {
    if (ranges.length != other.ranges.length) {
      return false;
    }
    for (var i = 0; i < ranges.length; i++) {
      if (ranges[i] != other.ranges[i]) {
        return false;
      }
    }
    return true;
  }

  Version? get lowest => ranges.isEmpty ? null : ranges.first.lo;

  Spec intersect(Spec other) {
    final out = <VersionRange>[];
    for (final a in ranges) {
      for (final b in other.ranges) {
        final lo = a.lo < b.lo ? b.lo : a.lo;
        final hi = b.hi < a.hi ? b.hi : a.hi;
        final r = VersionRange(lo, hi);
        if (!r.isEmpty) {
          out.add(r);
        }
      }
    }
    return _normalise(out);
  }

  Spec union(Spec other) => _normalise(<VersionRange>[...ranges, ...other.ranges]);

  Spec subtract(Spec other) {
    var current = ranges;
    for (final cut in other.ranges) {
      final next = <VersionRange>[];
      for (final r in current) {
        if (r.lo < cut.lo) {
          final hi = cut.lo < r.hi ? cut.lo : r.hi;
          final left = VersionRange(r.lo, hi);
          if (!left.isEmpty) {
            next.add(left);
          }
        }
        if (cut.hi < r.hi) {
          final lo = r.lo < cut.hi ? cut.hi : r.lo;
          final right = VersionRange(lo, r.hi);
          if (!right.isEmpty) {
            next.add(right);
          }
        }
      }
      current = next;
    }
    return _normalise(current);
  }

  @override
  String toString() => ranges.isEmpty ? '(nothing)' : ranges.map((r) => r.toString()).join(', or ');
}

/// Sorts, drops empties, and merges intervals that overlap or touch. Merging
/// touching intervals matters: [20,21) and [21,22) hold exactly the versions
/// [20,22) holds, and two sets that hold the same versions have to compare
/// equal or "agrees with the anchor" would depend on how the text was written.
Spec _normalise(List<VersionRange> input) {
  final kept = input.where((r) => !r.isEmpty).toList()
    ..sort((a, b) {
      final c = a.lo.compareTo(b.lo);
      return c != 0 ? c : a.hi.compareTo(b.hi);
    });
  final out = <VersionRange>[];
  for (final r in kept) {
    if (out.isNotEmpty && !(out.last.hi < r.lo)) {
      if (out.last.hi < r.hi) {
        out[out.length - 1] = VersionRange(out.last.lo, r.hi);
      }
      continue;
    }
    out.add(r);
  }
  return Spec(out);
}

/// Why a declaration could not be resolved.
class SpecParseException implements Exception {
  const SpecParseException(this.reason, this.text);

  /// The wire form of a models.UndecidedReason.
  final String reason;
  final String text;

  @override
  String toString() => '"$text": $reason';
}

/// Tags and aliases that name a moving target rather than a version. Every one
/// is reported as undecided with its own reason, never resolved to whatever it
/// happens to point at today.
const Set<String> floatingNames = <String>{
  'latest',
  'lts',
  'current',
  'stable',
  'node',
  'lts/*',
  'lts/latest',
  'alpine',
  'slim',
  'bookworm',
  'bullseye',
  'buster',
  'trixie',
  'lts-alpine',
  'lts-slim',
  'latest-alpine',
  'main',
  'master',
  'edge',
  'nightly',
  'rc',
  'system',
  'default',
};

/// Resolves one declared version value into a set of versions, or throws with
/// the reason it cannot be resolved. It never guesses.
Spec parseSpec(String raw, [String grammar = grammarBlock]) {
  var text = raw.trim();
  if (text.isEmpty) {
    throw SpecParseException('unreadable', raw);
  }
  text = _trimQuotes(text).trim();
  if (text.isEmpty) {
    throw SpecParseException('unreadable', raw);
  }

  if (text.contains(r'${{')) {
    throw SpecParseException('ci-expression', text);
  }
  if (text.contains(r'${') || text.contains(r'$(') || (text.startsWith(r'$') && text.length > 1)) {
    throw SpecParseException('variable', text);
  }
  if (text.contains('sha256:') || text.contains('@sha')) {
    throw SpecParseException('digest-pinned', text);
  }
  if (floatingNames.contains(text.toLowerCase())) {
    throw SpecParseException('floating-tag', text);
  }
  if (text == '*' || text == 'x' || text == 'X') {
    return Spec.any();
  }

  // A bracketed list is a set, not a conjunction: a CI matrix written
  // `[18, 20, 22]` declares three versions, and reading its commas the way
  // `>=3.9,<4`'s comma is read would intersect them into nothing.
  if (text.startsWith('[') && text.endsWith(']')) {
    final items = _splitOutsideQuotes(text.substring(1, text.length - 1).trim());
    if (items.isEmpty) {
      throw SpecParseException('unreadable', text);
    }
    var listUnion = Spec.empty;
    for (final item in items) {
      listUnion = listUnion.union(parseSpec(item, grammar));
    }
    return listUnion;
  }

  var union = Spec.empty;
  for (final alt in text.split('||')) {
    union = union.union(_parseConjunction(alt, grammar));
  }
  // Every term parsed and the result holds nothing. That is a real answer --
  // `>=20 <19` is unsatisfiable -- and it is not the same as "could not be
  // read", so it comes back as an empty set rather than as an exception.
  return union;
}

String _trimQuotes(String s) {
  var text = s;
  while (text.isNotEmpty && (text.startsWith('"') || text.startsWith("'"))) {
    text = text.substring(1);
  }
  while (text.isNotEmpty && (text.endsWith('"') || text.endsWith("'"))) {
    text = text.substring(0, text.length - 1);
  }
  return text;
}

Spec _parseConjunction(String text, String grammar) {
  final fields = _splitComparators(text);
  if (fields.isEmpty) {
    throw SpecParseException('unreadable', text);
  }
  var acc = Spec.any();
  var exclusions = Spec.empty;
  for (final f in fields) {
    final parsed = _parseComparator(f, grammar);
    if (parsed.exclude) {
      exclusions = exclusions.union(parsed.spec);
      continue;
    }
    acc = acc.intersect(parsed.spec);
  }
  return acc.subtract(exclusions);
}

const Set<String> _operatorOnly = <String>{
  '>=',
  '<=',
  '>',
  '<',
  '=',
  '==',
  '!=',
  '~=',
  '^',
  '~',
  '===',
};

/// Cuts a conjunction into comparators. A comma always separates; a space
/// separates only when it is not sitting between an operator and the version it
/// applies to, which is how `>= 3.9` is written in setup.cfg.
List<String> _splitComparators(String text) {
  final raw = text.replaceAll(',', ' ').split(RegExp(r'\s+')).where((s) => s.isNotEmpty).toList();
  final out = <String>[];
  for (var i = 0; i < raw.length; i++) {
    final tok = raw[i];
    if (_operatorOnly.contains(tok) && i + 1 < raw.length) {
      out.add(tok + raw[i + 1]);
      i++;
      continue;
    }
    out.add(tok);
  }
  return out;
}

class _Comparator {
  const _Comparator(this.spec, this.exclude);
  final Spec spec;
  final bool exclude;
}

_Comparator _parseComparator(String tok, String grammar) {
  final split = _splitOperator(tok);
  final op = split.$1;
  var rest = split.$2.trim();
  if (rest.startsWith('v') || rest.startsWith('V')) {
    rest = rest.substring(1);
  }
  // go.mod writes its toolchain as `go1.25.13`; the leading `go` is the
  // language's name, not part of the number.
  final lowered = rest.toLowerCase();
  if (lowered.startsWith('go1') || lowered.startsWith('go 1')) {
    rest = rest.substring(2).trim();
  }
  if (rest.isEmpty) {
    throw SpecParseException('unreadable', tok);
  }
  if (floatingNames.contains(rest.toLowerCase())) {
    throw SpecParseException('floating-tag', tok);
  }

  final parts = _parseParts(rest);
  final base = parts.$1;
  final precision = parts.$2;
  final wildcard = parts.$3;
  final block = _blockFor(base, precision);

  if (grammar == grammarPep440) {
    return _pep440Comparator(tok, op, base, precision, wildcard, block);
  }

  switch (op) {
    case '':
    case '=':
    case '==':
    case '===':
      return _Comparator(block, false);
    case '!=':
    case '!':
      return _Comparator(block, true);
    case '>=':
      return _Comparator(
        Spec(<VersionRange>[VersionRange(block.ranges.first.lo, Version.unbounded)]),
        false,
      );
    case '>':
      return _Comparator(
        Spec(<VersionRange>[VersionRange(block.ranges.first.hi, Version.unbounded)]),
        false,
      );
    case '<':
      return _Comparator(
        Spec(<VersionRange>[VersionRange(Version.zero, block.ranges.first.lo)]),
        false,
      );
    case '<=':
      return _Comparator(
        Spec(<VersionRange>[VersionRange(Version.zero, block.ranges.first.hi)]),
        false,
      );
    case '^':
      return _Comparator(_caretRange(base, precision), false);
    case '~':
      return _Comparator(_tildeRange(base, precision), false);
    case '~=':
      return _Comparator(_compatibleRelease(base, precision), false);
    default:
      throw SpecParseException('unreadable', tok);
  }
}

/// Reads one comparator under Python's grammar.
///
/// The difference from the block grammar above is one sentence: PEP 440
/// compares against the version as written, padded with zeros, and never
/// against the block that version starts. So `>3.9` admits 3.9.18 -- 3.9.18 is
/// above 3.9.0 -- where npm's `>18` excludes every 18.x; and `<=3.12` stops at
/// 3.12.0 where npm's `<=18` admits all of 18.x. Reading a requires-python
/// with npm's rule reports a repository pinned to 3.9.18 as contradicting
/// `>3.9`, which pip does not, and reports one pinned to 3.12.4 as satisfying
/// `<=3.12`, which pip also does not.
///
/// A prefix match keeps the block, because that is what PEP 440's own wildcard
/// form means: `==3.9.*` is every 3.9, and `==3.9` is 3.9.0 alone.
_Comparator _pep440Comparator(
    String tok, String op, Version base, int precision, bool wildcard, Spec block) {
  final exact = Spec(<VersionRange>[VersionRange(base, _nextVersion(base))]);
  switch (op) {
    case '':
    case '=':
      // PEP 440 defines no bare version and no single `=`. A
      // `requires-python = "3.9"` is not a specifier pip can read, and
      // guessing whether its author meant 3.9.0 or every 3.9 is the guess this
      // app does not make.
      throw SpecParseException('unreadable', tok);
    case '==':
    case '===':
      return _Comparator(wildcard ? block : exact, false);
    case '!=':
      return _Comparator(wildcard ? block : exact, true);
    case '>=':
      return _Comparator(
        Spec(<VersionRange>[VersionRange(base, Version.unbounded)]),
        false,
      );
    case '>':
      return _Comparator(
        Spec(<VersionRange>[VersionRange(_nextVersion(base), Version.unbounded)]),
        false,
      );
    case '<':
      return _Comparator(Spec(<VersionRange>[VersionRange(Version.zero, base)]), false);
    case '<=':
      return _Comparator(
        Spec(<VersionRange>[VersionRange(Version.zero, _nextVersion(base))]),
        false,
      );
    case '~=':
      // Python's compatible-release operator, which is the same set under both
      // grammars: `~=3.11` is `>=3.11, ==3.*`.
      return _Comparator(_compatibleRelease(base, precision), false);
    default:
      // `^` and `~` are npm's, and `!` alone is nobody's. A Python file that
      // carries one is reported unreadable rather than read as npm.
      throw SpecParseException('unreadable', tok);
  }
}

/// The version immediately above v in this app's three-part lattice. It is what
/// turns PEP 440's closed ends into the half-open intervals everything here is
/// stated in.
Version _nextVersion(Version v) => Version(v.major, v.minor, v.patch + 1);

(String, String) _splitOperator(String tok) {
  for (final op in <String>['===', '==', '>=', '<=', '!=', '~=', '>', '<', '=', '^', '~', '!']) {
    if (tok.startsWith(op)) {
      return (op, tok.substring(op.length));
    }
  }
  return ('', tok);
}

/// Reads the numeric parts of a version, how many of them were written, and
/// whether a wildcard ended it. Under the block grammar `1.25.x` is the same
/// declaration as `1.25`; under PEP 440 the two differ -- `==3.9.*` is the
/// whole minor and `==3.9` is exactly 3.9.0 -- so which one was written is
/// reported rather than thrown away.
(Version, int, bool) _parseParts(String input) {
  var text = input;
  final cut = text.indexOf(RegExp(r'[-+]'));
  if (cut >= 0) {
    text = text.substring(0, cut);
  }
  if (text.isEmpty) {
    throw SpecParseException('unreadable', input);
  }
  final fields = text.split('.');
  var major = 0;
  var minor = 0;
  var patch = 0;
  var precision = 0;
  var wildcard = false;
  for (var i = 0; i < fields.length; i++) {
    if (i > 2) {
      // A fourth part is not a version this app can order.
      throw SpecParseException('unreadable', input);
    }
    final f = fields[i];
    if (f == 'x' || f == 'X' || f == '*' || f.isEmpty) {
      wildcard = f.isNotEmpty;
      break;
    }
    final n = int.tryParse(f);
    if (n == null || n < 0 || n >= unboundedMajor) {
      throw SpecParseException('unreadable', input);
    }
    switch (i) {
      case 0:
        major = n;
      case 1:
        minor = n;
      case 2:
        patch = n;
    }
    precision = i + 1;
  }
  if (precision == 0) {
    throw SpecParseException('unreadable', input);
  }
  return (Version(major, minor, patch), precision, wildcard);
}

Spec _blockFor(Version v, int precision) {
  switch (precision) {
    case 1:
      return Spec(<VersionRange>[VersionRange(Version(v.major), Version(v.major + 1))]);
    case 2:
      return Spec(<VersionRange>[
        VersionRange(Version(v.major, v.minor), Version(v.major, v.minor + 1)),
      ]);
    default:
      return Spec(<VersionRange>[VersionRange(v, Version(v.major, v.minor, v.patch + 1))]);
  }
}

Spec _caretRange(Version v, int precision) {
  if (v.major > 0 || precision == 1) {
    return Spec(<VersionRange>[VersionRange(v, Version(v.major + 1))]);
  }
  if (v.minor > 0 || precision == 2) {
    return Spec(<VersionRange>[VersionRange(v, Version(0, v.minor + 1))]);
  }
  return Spec(<VersionRange>[VersionRange(v, Version(0, 0, v.patch + 1))]);
}

Spec _tildeRange(Version v, int precision) {
  if (precision == 1) {
    return Spec(<VersionRange>[VersionRange(v, Version(v.major + 1))]);
  }
  return Spec(<VersionRange>[VersionRange(v, Version(v.major, v.minor + 1))]);
}

Spec _compatibleRelease(Version v, int precision) {
  if (precision < 2) {
    // `~=3` has no meaning: the operator needs a part to hold fixed.
    throw SpecParseException('unreadable', v.toString());
  }
  if (precision == 2) {
    return Spec(<VersionRange>[VersionRange(v, Version(v.major + 1))]);
  }
  return Spec(<VersionRange>[VersionRange(v, Version(v.major, v.minor + 1))]);
}

/// Splits on commas that are not inside a quoted item, so a list entry that is
/// itself a comma-joined range survives as one item.
List<String> _splitOutsideQuotes(String text) {
  final out = <String>[];
  final buf = StringBuffer();
  var quote = '';
  for (final c in text.split('')) {
    if (quote.isNotEmpty) {
      if (c == quote) {
        quote = '';
      }
      buf.write(c);
      continue;
    }
    if (c == '"' || c == "'") {
      quote = c;
      buf.write(c);
      continue;
    }
    if (c == ',') {
      if (buf.toString().trim().isNotEmpty) {
        out.add(buf.toString().trim());
      }
      buf.clear();
      continue;
    }
    buf.write(c);
  }
  if (buf.toString().trim().isNotEmpty) {
    out.add(buf.toString().trim());
  }
  return out;
}

/// Whether a declaration already says which way it is open. A value that does
/// is left exactly as written.
bool hasComparisonOperator(String text) => RegExp(r'[<>=~^!*x|,\[]').hasMatch(text);
