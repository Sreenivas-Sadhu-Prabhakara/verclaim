/// The detectors, ported from backend/domain/detect.go and bundle.go.
///
/// A detector reads one file shape and reports the declaration sites it found.
/// It resolves nothing: the value it reports is the text as written, and the
/// catalogue and the version grammar decide what that text means.
library;

import 'version.dart' show grammarBlock, grammarPep440;

/// The catalogue codes. A code is a promise: it identifies the same declaration
/// site in every version of this app.
const String siteNodeNvmrc = 'NODE-NVMRC';
const String siteNodeVersionFile = 'NODE-VERSION-FILE';
const String siteNodeToolVersions = 'NODE-TOOL-VERSIONS';
const String siteNodeMise = 'NODE-MISE';
const String siteNodeVolta = 'NODE-VOLTA';
const String siteNodeEngines = 'NODE-ENGINES';
const String siteNodePackageManager = 'NODE-PACKAGE-MANAGER';
const String siteNodeDockerImage = 'NODE-DOCKER-IMAGE';
const String siteNodeWorkflow = 'NODE-WORKFLOW';
const String siteNodeNetlify = 'NODE-NETLIFY';

const String sitePythonVersionFile = 'PY-VERSION-FILE';
const String sitePythonToolVersions = 'PY-TOOL-VERSIONS';
const String sitePythonMise = 'PY-MISE';
const String sitePythonRequires = 'PY-REQUIRES-PYTHON';
const String sitePythonSetupCfg = 'PY-SETUP-CFG';
const String sitePythonDockerImage = 'PY-DOCKER-IMAGE';
const String sitePythonWorkflow = 'PY-WORKFLOW';
const String sitePythonNetlify = 'PY-NETLIFY';

const String siteGoVersionFile = 'GO-VERSION-FILE';
const String siteGoToolVersions = 'GO-TOOL-VERSIONS';
const String siteGoMise = 'GO-MISE';
const String siteGoModLanguage = 'GO-MOD-LANGUAGE';
const String siteGoModToolchain = 'GO-MOD-TOOLCHAIN';
const String siteGoDockerImage = 'GO-DOCKER-IMAGE';
const String siteGoWorkflow = 'GO-WORKFLOW';
const String siteGoNetlify = 'GO-NETLIFY';

/// Every code a detector here can produce, in the order the catalogue ships
/// them.
const List<String> allSiteCodes = <String>[
  siteNodeNvmrc, siteNodeVersionFile, siteNodeToolVersions, siteNodeMise,
  siteNodeVolta, siteNodeEngines, siteNodePackageManager, siteNodeDockerImage,
  siteNodeWorkflow, siteNodeNetlify,
  sitePythonVersionFile, sitePythonToolVersions, sitePythonMise, sitePythonRequires,
  sitePythonSetupCfg, sitePythonDockerImage, sitePythonWorkflow, sitePythonNetlify,
  siteGoVersionFile, siteGoToolVersions, siteGoMise, siteGoModLanguage,
  siteGoModToolchain, siteGoDockerImage, siteGoWorkflow, siteGoNetlify,
];

/// One file of a repository, as text, with the path it was found at.
class InputFile {
  const InputFile({required this.path, required this.content});

  final String path;
  final String content;
}

/// One declaration as it was found, before the catalogue has been consulted and
/// before the value has been resolved.
class RawSite {
  const RawSite({
    required this.code,
    required this.path,
    required this.line,
    required this.locator,
    required this.value,
    this.tool = '',
    this.forcedReason = '',
    this.grammar = grammarBlock,
  });

  final String code;
  final String path;
  final int line;
  final String locator;
  final String value;
  final String tool;

  /// Short-circuits the version grammar for a declaration that is unresolvable
  /// for a reason the grammar cannot see from the text alone. Carries the wire
  /// form of an UndecidedReason.
  final String forcedReason;

  /// The rule book the value is written in. The detector sets it because the
  /// detector is what knows the file format: a requires-python is a PEP 440
  /// specifier and an engines.node is an npm range, and the two read `>3.9`
  /// and `>18` by different rules.
  final String grammar;
}

/// What one file produced: the declaration sites found in it, and whether the
/// reader was stopped by the file's own syntax before the end.
class DetectResult {
  const DetectResult(this.sites, {this.partlyRead = false});

  final List<RawSite> sites;

  /// True when the file's shape was recognised but its syntax broke part-way,
  /// so [sites] holds what was read BEFORE the break and anything after it is
  /// not in this census.
  final bool partlyRead;
}

/// The kind of file a path names.
enum FileShape {
  none,
  nvmrc,
  nodeVersion,
  pythonVersion,
  goVersion,
  toolVersions,
  mise,
  packageJson,
  pyproject,
  setupCfg,
  goMod,
  netlify,
  dockerfile,
  githubWorkflow,
}

/// Puts a path into the one form every row is anchored with.
String normalisePath(String p) {
  var out = p.trim().replaceAll(r'\', '/');
  while (out.startsWith('./')) {
    out = out.substring(2);
  }
  while (out.startsWith('/')) {
    out = out.substring(1);
  }
  while (out.endsWith('/')) {
    out = out.substring(0, out.length - 1);
  }
  return out;
}

String _baseName(String p) {
  final i = p.lastIndexOf('/');
  return i < 0 ? p : p.substring(i + 1);
}

/// Classifies a path. It is the whole of this app's "which files count" answer.
FileShape shapeOf(String raw) {
  final p = normalisePath(raw);
  if (p.isEmpty) {
    return FileShape.none;
  }
  final base = _baseName(p);
  final lower = base.toLowerCase();

  if (p.contains('.github/workflows/') &&
      (p.toLowerCase().endsWith('.yml') || p.toLowerCase().endsWith('.yaml'))) {
    return FileShape.githubWorkflow;
  }
  switch (base) {
    case '.nvmrc':
      return FileShape.nvmrc;
    case '.node-version':
      return FileShape.nodeVersion;
    case '.python-version':
      return FileShape.pythonVersion;
    case '.go-version':
      return FileShape.goVersion;
    case '.tool-versions':
      return FileShape.toolVersions;
    case 'mise.toml':
    case '.mise.toml':
    case 'mise.local.toml':
    case '.mise.local.toml':
      return FileShape.mise;
    case 'package.json':
      return FileShape.packageJson;
    case 'pyproject.toml':
      return FileShape.pyproject;
    case 'setup.cfg':
      return FileShape.setupCfg;
    case 'go.mod':
      return FileShape.goMod;
    case 'netlify.toml':
      return FileShape.netlify;
  }
  if (base == 'config.toml' && (p.contains('.mise/') || p.contains('mise/'))) {
    return FileShape.mise;
  }
  if (lower == 'dockerfile' ||
      lower == 'containerfile' ||
      lower.startsWith('dockerfile.') ||
      lower.endsWith('.dockerfile')) {
    return FileShape.dockerfile;
  }
  return FileShape.none;
}

bool isCandidate(String p) => shapeOf(p) != FileShape.none;

/// The directory names a walk does not descend into. They hold somebody else's
/// declarations.
const List<String> skippedDirectories = <String>[
  '.git', '.hg', '.svn',
  'node_modules', 'bower_components', 'vendor', 'third_party',
  '.venv', 'venv', 'env', 'site-packages', '__pycache__', '.tox', '.nox',
  'dist', 'build', 'out', 'target', 'coverage', '.next', '.nuxt', '.output',
  '.terraform', '.gradle', '.idea', '.vscode', 'Pods', '.dart_tool',
];

/// The marker that delimits a file inside a bundle. The format is what `head`
/// prints when it is given more than one file.
const String bundleMarkerPrefix = '==> ';
const String bundleMarkerSuffix = ' <==';

/// Thrown when a bundle cannot be read.
class BundleException implements Exception {
  const BundleException(this.message);
  final String message;
  @override
  String toString() => message;
}

/// Splits `head`-style output back into files.
List<InputFile> parseBundle(String text) {
  if (text.trim().isEmpty) {
    throw const BundleException('the bundle is empty');
  }
  final lines = text.replaceAll('\r\n', '\n').split('\n');
  final out = <InputFile>[];
  String? current;
  var body = <String>[];

  void flush() {
    if (current == null) {
      return;
    }
    while (body.isNotEmpty && body.last.trim().isEmpty) {
      body.removeLast();
    }
    out.add(InputFile(path: normalisePath(current!), content: body.join('\n')));
    current = null;
    body = <String>[];
  }

  for (final line in lines) {
    final trimmed = line.replaceAll(RegExp(r'[ \t]+$'), '');
    if (trimmed.startsWith(bundleMarkerPrefix) && trimmed.endsWith(bundleMarkerSuffix)) {
      flush();
      current = trimmed.substring(
          bundleMarkerPrefix.length, trimmed.length - bundleMarkerSuffix.length);
      continue;
    }
    if (current == null) {
      continue;
    }
    body.add(line);
  }
  flush();

  if (out.isEmpty) {
    throw const BundleException(
        'no ==> PATH <== marker in the text, so there is nothing to anchor a row to');
  }
  return out;
}

/// Writes files back out in the same format, so a round trip is exact.
String formatBundle(List<InputFile> files) {
  final b = StringBuffer();
  for (var i = 0; i < files.length; i++) {
    if (i > 0) {
      b.write('\n');
    }
    b..write(bundleMarkerPrefix)..write(files[i].path)..write(bundleMarkerSuffix)..write('\n');
    b.write(files[i].content);
    if (!files[i].content.endsWith('\n')) {
      b.write('\n');
    }
  }
  return b.toString();
}

/// Reads one file and reports every declaration site in it.
DetectResult detect(InputFile file) {
  final path = normalisePath(file.path);
  // A UTF-8 byte-order mark is an encoding marker and not content. It is
  // stripped here, once, for every shape: left in place it makes the first
  // value of a .nvmrc unreadable and stops the JSON reader on the first byte,
  // and neither is a fact about the repository. It sits before the first
  // newline, so no line number moves.
  final content =
      file.content.startsWith('\uFEFF') ? file.content.substring(1) : file.content;
  switch (shapeOf(path)) {
    case FileShape.nvmrc:
      return DetectResult(_wholeFileSite(siteNodeNvmrc, path, content));
    case FileShape.nodeVersion:
      return DetectResult(_wholeFileSite(siteNodeVersionFile, path, content));
    case FileShape.pythonVersion:
      return DetectResult(_wholeFileSite(sitePythonVersionFile, path, content));
    case FileShape.goVersion:
      return DetectResult(_wholeFileSite(siteGoVersionFile, path, content));
    case FileShape.toolVersions:
      return DetectResult(_detectToolVersions(path, content));
    case FileShape.mise:
      return DetectResult(_detectMise(path, content));
    case FileShape.packageJson:
      return _detectPackageJson(path, content);
    case FileShape.pyproject:
      return DetectResult(_detectPyProject(path, content));
    case FileShape.setupCfg:
      return DetectResult(_detectSetupCfg(path, content));
    case FileShape.goMod:
      return DetectResult(_detectGoMod(path, content));
    case FileShape.netlify:
      return DetectResult(_detectNetlify(path, content));
    case FileShape.dockerfile:
      return DetectResult(_detectDockerfile(path, content));
    case FileShape.githubWorkflow:
      return DetectResult(_detectWorkflow(path, content));
    case FileShape.none:
      return const DetectResult(<RawSite>[]);
  }
}

List<String> _splitLines(String content) =>
    content.replaceAll('\r\n', '\n').replaceAll('\r', '\n').split('\n');

List<RawSite> _wholeFileSite(String code, String path, String content) {
  final lines = _splitLines(content);
  for (var i = 0; i < lines.length; i++) {
    final text = lines[i].trim();
    if (text.isEmpty || text.startsWith('#')) {
      continue;
    }
    return <RawSite>[
      RawSite(code: code, path: path, line: i + 1, locator: 'the whole file', value: text),
    ];
  }
  return const <RawSite>[];
}

const Map<String, List<String>> _toolNames = <String, List<String>>{
  'nodejs': <String>[siteNodeToolVersions, siteNodeMise],
  'node': <String>[siteNodeToolVersions, siteNodeMise],
  'python': <String>[sitePythonToolVersions, sitePythonMise],
  'golang': <String>[siteGoToolVersions, siteGoMise],
  'go': <String>[siteGoToolVersions, siteGoMise],
};

List<RawSite> _detectToolVersions(String path, String content) {
  final out = <RawSite>[];
  final lines = _splitLines(content);
  for (var i = 0; i < lines.length; i++) {
    final fields =
        _stripHash(lines[i]).split(RegExp(r'\s+')).where((f) => f.isNotEmpty).toList();
    if (fields.length < 2) {
      continue;
    }
    final names = _toolNames[fields[0].toLowerCase()];
    if (names == null) {
      continue;
    }
    final value = fields.length > 2 ? '[${fields.sublist(1).join(', ')}]' : fields[1];
    out.add(RawSite(
        code: names[0], path: path, line: i + 1, locator: fields[0], value: value));
  }
  return out;
}

List<RawSite> _detectMise(String path, String content) {
  final out = <RawSite>[];
  final lines = _splitLines(content);
  var inTools = false;
  for (var i = 0; i < lines.length; i++) {
    final text = _stripHash(lines[i]).trim();
    if (text.startsWith('[')) {
      inTools = text == '[tools]';
      continue;
    }
    if (!inTools) {
      continue;
    }
    final kv = _splitAssignment(text);
    if (kv == null) {
      continue;
    }
    final names = _toolNames[kv.$1.toLowerCase()];
    if (names == null) {
      continue;
    }
    out.add(RawSite(
      code: names[1],
      path: path,
      line: i + 1,
      locator: '[tools] ${kv.$1}',
      value: _unwrapInlineTable(kv.$2),
    ));
  }
  return out;
}

String _unwrapInlineTable(String value) {
  final text = value.trim();
  if (!text.startsWith('{')) {
    return text;
  }
  var inner = text.substring(1);
  if (inner.endsWith('}')) {
    inner = inner.substring(0, inner.length - 1);
  }
  for (final part in inner.split(',')) {
    final kv = _splitAssignment(part.trim());
    if (kv != null && kv.$1.toLowerCase() == 'version') {
      return kv.$2.trim();
    }
  }
  return text;
}

const Map<String, List<String>> _packageJsonPaths = <String, List<String>>{
  'engines.node': <String>[siteNodeEngines, 'engines.node'],
  'packageManager': <String>[siteNodePackageManager, 'packageManager'],
  'volta.node': <String>[siteNodeVolta, 'volta.node'],
};

/// Reads the three declarations a package.json can carry.
///
/// It returns what it read AND whether the document parsed to the end, because
/// a package.json that does not parse is not a package.json that declares
/// nothing. The two are told apart in the census: the sites found before the
/// syntax error are reported as ordinary rows, and the file is named as one
/// this census only read part of.
DetectResult _detectPackageJson(String path, String content) {
  final scan = _scanJsonScalars(content, _packageJsonPaths.keys.toSet());
  final out = <RawSite>[];
  for (final h in scan.scalars) {
    final entry = _packageJsonPaths[h.path]!;
    var tool = '';
    var forced = '';
    if (entry[0] == siteNodePackageManager) {
      tool = _splitToolPin(h.value);
      if (tool.isEmpty) {
        forced = 'unreadable';
      }
    }
    out.add(RawSite(
      code: entry[0],
      path: path,
      line: h.line,
      locator: entry[1],
      value: h.value,
      tool: tool,
      forcedReason: forced,
    ));
  }
  return DetectResult(out, partlyRead: !scan.whole);
}

/// Reads the tool out of `pnpm@10.28.1`. The tool name matters: two
/// packageManager lines pinning different tools are not two answers to one
/// question, and comparing them would invent a conflict.
String _splitToolPin(String value) {
  var text = _trimOuterQuotes(value.trim()).trim();
  final plus = text.indexOf('+');
  if (plus >= 0) {
    text = text.substring(0, plus);
  }
  final at = text.lastIndexOf('@');
  if (at <= 0 || at == text.length - 1) {
    return '';
  }
  return text.substring(0, at).toLowerCase();
}

String _trimOuterQuotes(String s) {
  var text = s;
  if (text.length >= 2 &&
      ((text.startsWith('"') && text.endsWith('"')) ||
          (text.startsWith("'") && text.endsWith("'")))) {
    text = text.substring(1, text.length - 1);
  }
  return text;
}

class _JsonScalar {
  const _JsonScalar(this.path, this.value, this.line);
  final String path;
  final String value;
  final int line;
}

/// What one JSON document yielded: the scalars at the wanted paths, and
/// whether the reader reached the end of the document.
class _JsonScan {
  const _JsonScan(this.scalars, this.whole);
  final List<_JsonScalar> scalars;
  final bool whole;
}

class _JsonSyntaxError implements Exception {
  const _JsonSyntaxError();
}

/// Walks a JSON document and reports the scalar values at the wanted dotted
/// paths, with the line each key sits on.
///
/// This is a token walk rather than a call to `jsonDecode`, for the reason the
/// Go side uses a streaming decoder: a document that stops parsing part-way
/// still declares whatever it declared before the break, and `jsonDecode` is
/// all-or-nothing. Nothing is guessed past the break -- the walk does not
/// resume, and every value returned was read off a real line -- but nothing
/// already read is thrown away either. Discarding it is what made a truncated
/// package.json report a repository as declaring nothing at all.
///
/// It is strict in the same places encoding/json is strict: a trailing comma,
/// an unquoted key, a stray literal and a second document after the first are
/// all syntax errors here too, so the two evaluators agree about which files
/// are whole.
_JsonScan _scanJsonScalars(String content, Set<String> want) {
  final reader = _JsonReader(content, want);
  try {
    reader.value('', 1);
    reader.skipSpace();
    if (!reader.atEnd) {
      // `{} {}` is not one document.
      return _JsonScan(reader.out, false);
    }
  } on _JsonSyntaxError {
    return _JsonScan(reader.out, false);
  }
  return _JsonScan(reader.out, true);
}

/// A minimal JSON token walk. It exists to answer one question -- what scalar
/// sits at each wanted dotted path, and on which line -- and it reads the
/// document once, forwards, keeping what it has collected when the syntax
/// breaks.
class _JsonReader {
  _JsonReader(this.src, this.want) : _lineStarts = _lineStartsOf(src);

  final String src;
  final Set<String> want;
  final List<int> _lineStarts;
  final List<_JsonScalar> out = <_JsonScalar>[];
  int pos = 0;

  bool get atEnd => pos >= src.length;

  static List<int> _lineStartsOf(String s) {
    final starts = <int>[0];
    for (var i = 0; i < s.length; i++) {
      if (s.codeUnitAt(i) == 0x0a) {
        starts.add(i + 1);
      }
    }
    return starts;
  }

  /// The 1-based line an offset falls on.
  int lineAt(int offset) {
    var lo = 0;
    var hi = _lineStarts.length - 1;
    while (lo < hi) {
      final mid = (lo + hi + 1) >> 1;
      if (_lineStarts[mid] <= offset) {
        lo = mid;
      } else {
        hi = mid - 1;
      }
    }
    return lo + 1;
  }

  void skipSpace() {
    while (pos < src.length) {
      final c = src.codeUnitAt(pos);
      if (c == 0x20 || c == 0x09 || c == 0x0a || c == 0x0d) {
        pos++;
        continue;
      }
      return;
    }
  }

  Never fail() => throw const _JsonSyntaxError();

  /// Reads one value at [prefix]. [keyLine] is the line the key that
  /// introduced it sits on, which is what a row anchors to.
  void value(String prefix, int keyLine) {
    skipSpace();
    if (atEnd) {
      fail();
    }
    final c = src[pos];
    if (c == '{') {
      object(prefix);
      return;
    }
    if (c == '[') {
      array(prefix, keyLine);
      return;
    }
    final text = scalar();
    if (want.contains(prefix)) {
      out.add(_JsonScalar(prefix, text, keyLine));
    }
  }

  void object(String prefix) {
    pos++; // '{'
    skipSpace();
    if (!atEnd && src[pos] == '}') {
      pos++;
      return;
    }
    while (true) {
      skipSpace();
      if (atEnd || src[pos] != '"') {
        fail();
      }
      final name = string();
      // The offset is read AFTER the key, because it is the end of the token
      // just consumed; a key and its closing quote are on one line.
      final keyLine = lineAt(pos - 1);
      skipSpace();
      if (atEnd || src[pos] != ':') {
        fail();
      }
      pos++;
      final child = prefix.isEmpty ? name : '$prefix.$name';
      value(child, keyLine);
      skipSpace();
      if (atEnd) {
        fail();
      }
      if (src[pos] == ',') {
        pos++;
        continue;
      }
      if (src[pos] == '}') {
        pos++;
        return;
      }
      fail();
    }
  }

  void array(String prefix, int keyLine) {
    pos++; // '['
    skipSpace();
    if (!atEnd && src[pos] == ']') {
      pos++;
      return;
    }
    while (true) {
      value('$prefix[]', keyLine);
      skipSpace();
      if (atEnd) {
        fail();
      }
      if (src[pos] == ',') {
        pos++;
        continue;
      }
      if (src[pos] == ']') {
        pos++;
        return;
      }
      fail();
    }
  }

  /// Reads a string, returning it decoded. The escapes are JSON's own.
  String string() {
    pos++; // opening quote
    final b = StringBuffer();
    while (true) {
      if (atEnd) {
        fail();
      }
      final c = src[pos];
      if (c == '"') {
        pos++;
        return b.toString();
      }
      if (c == r'\') {
        pos++;
        if (atEnd) {
          fail();
        }
        final e = src[pos];
        pos++;
        switch (e) {
          case '"':
            b.write('"');
          case r'\':
            b.write(r'\');
          case '/':
            b.write('/');
          case 'b':
            b.write('\b');
          case 'f':
            b.write('\f');
          case 'n':
            b.write('\n');
          case 'r':
            b.write('\r');
          case 't':
            b.write('\t');
          case 'u':
            if (pos + 4 > src.length) {
              fail();
            }
            final hex = src.substring(pos, pos + 4);
            final code = int.tryParse(hex, radix: 16);
            if (code == null) {
              fail();
            }
            b.writeCharCode(code);
            pos += 4;
          default:
            fail();
        }
        continue;
      }
      if (c.codeUnitAt(0) < 0x20) {
        fail();
      }
      b.write(c);
      pos++;
    }
  }

  /// Reads a string, number or literal and returns it as the text a row
  /// reports. A number keeps the digits as they were written, which is what
  /// the Go side's decoder does with UseNumber; null reads as empty, because
  /// a null declares no version.
  String scalar() {
    if (src[pos] == '"') {
      return string();
    }
    if (src.startsWith('true', pos)) {
      pos += 4;
      return 'true';
    }
    if (src.startsWith('false', pos)) {
      pos += 5;
      return 'false';
    }
    if (src.startsWith('null', pos)) {
      pos += 4;
      return '';
    }
    final start = pos;
    while (pos < src.length && _numberChars.contains(src[pos])) {
      pos++;
    }
    final text = src.substring(start, pos);
    if (!_numberPattern.hasMatch(text)) {
      fail();
    }
    return text;
  }
}

const String _numberChars = '-+.eE0123456789';
final RegExp _numberPattern = RegExp(r'^-?(0|[1-9]\d*)(\.\d+)?([eE][-+]?\d+)?$');

List<RawSite> _detectPyProject(String path, String content) {
  final out = <RawSite>[];
  final lines = _splitLines(content);
  var section = '';
  for (var i = 0; i < lines.length; i++) {
    final text = _stripHash(lines[i]).trim();
    if (text.startsWith('[')) {
      section = text;
      continue;
    }
    if (section != '[project]') {
      continue;
    }
    final kv = _splitAssignment(text);
    if (kv == null || kv.$1.toLowerCase() != 'requires-python') {
      continue;
    }
    out.add(RawSite(
      code: sitePythonRequires,
      path: path,
      line: i + 1,
      locator: '[project] requires-python',
      grammar: grammarPep440,
      value: kv.$2.trim(),
    ));
  }
  return out;
}

List<RawSite> _detectSetupCfg(String path, String content) {
  final out = <RawSite>[];
  final lines = _splitLines(content);
  var section = '';
  for (var i = 0; i < lines.length; i++) {
    final text = _stripHash(lines[i]).trim();
    if (text.startsWith('[')) {
      section = text;
      continue;
    }
    if (section != '[options]') {
      continue;
    }
    final kv = _splitAssignment(text);
    if (kv == null || kv.$1.toLowerCase() != 'python_requires') {
      continue;
    }
    out.add(RawSite(
      code: sitePythonSetupCfg,
      path: path,
      line: i + 1,
      locator: '[options] python_requires',
      grammar: grammarPep440,
      value: kv.$2.trim(),
    ));
  }
  return out;
}

List<RawSite> _detectGoMod(String path, String content) {
  final out = <RawSite>[];
  final lines = _splitLines(content);
  for (var i = 0; i < lines.length; i++) {
    var text = lines[i];
    final comment = text.indexOf('//');
    if (comment >= 0) {
      text = text.substring(0, comment);
    }
    final fields = text.trim().split(RegExp(r'\s+')).where((f) => f.isNotEmpty).toList();
    if (fields.length < 2) {
      continue;
    }
    if (fields[0] == 'go') {
      out.add(RawSite(
          code: siteGoModLanguage,
          path: path,
          line: i + 1,
          locator: 'the go directive',
          value: fields[1]));
    } else if (fields[0] == 'toolchain') {
      out.add(RawSite(
          code: siteGoModToolchain,
          path: path,
          line: i + 1,
          locator: 'the toolchain directive',
          value: fields[1],
          tool: 'go-toolchain'));
    }
  }
  return out;
}

const Map<String, String> _netlifyKeys = <String, String>{
  'NODE_VERSION': siteNodeNetlify,
  'PYTHON_VERSION': sitePythonNetlify,
  'GO_VERSION': siteGoNetlify,
};

List<RawSite> _detectNetlify(String path, String content) {
  final out = <RawSite>[];
  final lines = _splitLines(content);
  for (var i = 0; i < lines.length; i++) {
    final kv = _splitAssignment(_stripHash(lines[i]).trim());
    if (kv == null) {
      continue;
    }
    final code = _netlifyKeys[kv.$1.toUpperCase()];
    if (code == null) {
      continue;
    }
    out.add(RawSite(
        code: code, path: path, line: i + 1, locator: kv.$1, value: kv.$2.trim()));
  }
  return out;
}

const Map<String, String> _dockerImages = <String, String>{
  'node': siteNodeDockerImage,
  'nodejs': siteNodeDockerImage,
  'python': sitePythonDockerImage,
  'golang': siteGoDockerImage,
  'go': siteGoDockerImage,
  'cimg/go': siteGoDockerImage,
};

List<RawSite> _detectDockerfile(String path, String content) {
  final out = <RawSite>[];
  final lines = _splitLines(content);
  for (var i = 0; i < lines.length; i++) {
    final fields =
        _stripHash(lines[i]).trim().split(RegExp(r'\s+')).where((f) => f.isNotEmpty).toList();
    if (fields.length < 2 || fields[0].toUpperCase() != 'FROM') {
      continue;
    }
    var ref = '';
    for (final f in fields.sublist(1)) {
      if (f.startsWith('--')) {
        continue;
      }
      ref = f;
      break;
    }
    if (ref.isEmpty) {
      continue;
    }
    final site = _dockerSiteFor(ref, path, i + 1);
    if (site != null) {
      out.add(site);
    }
  }
  return out;
}

RawSite? _dockerSiteFor(String ref, String path, int line) {
  final parts = _splitImageRef(ref);
  final name = parts.$1;
  final tag = parts.$2;
  final digest = parts.$3;
  var code = _dockerImages[name.toLowerCase()];
  if (code == null) {
    final slash = name.lastIndexOf('/');
    final last = slash < 0 ? name : name.substring(slash + 1);
    code = _dockerImages[last.toLowerCase()];
    if (code == null) {
      return null;
    }
  }
  if (digest.isNotEmpty) {
    return RawSite(
        code: code,
        path: path,
        line: line,
        locator: 'FROM $name',
        value: digest,
        forcedReason: 'digest-pinned');
  }
  if (tag.isEmpty) {
    return RawSite(
        code: code,
        path: path,
        line: line,
        locator: 'FROM $name',
        value: name,
        forcedReason: 'untagged-image');
  }
  return RawSite(code: code, path: path, line: line, locator: 'FROM $name', value: tag);
}

(String, String, String) _splitImageRef(String ref) {
  final at = ref.indexOf('@');
  if (at >= 0) {
    return (ref.substring(0, at), '', ref.substring(at + 1));
  }
  final slash = ref.lastIndexOf('/');
  final colon = ref.lastIndexOf(':');
  if (colon > slash) {
    return (ref.substring(0, colon), ref.substring(colon + 1), '');
  }
  return (ref, '', '');
}

const Map<String, String> _workflowKeys = <String, String>{
  'node-version': siteNodeWorkflow,
  'python-version': sitePythonWorkflow,
  'go-version': siteGoWorkflow,
};

const Map<String, String> _workflowFileKeys = <String, String>{
  'node-version-file': siteNodeWorkflow,
  'python-version-file': sitePythonWorkflow,
  'go-version-file': siteGoWorkflow,
};

List<RawSite> _detectWorkflow(String path, String content) {
  final lines = _splitLines(content);
  final out = <RawSite>[];
  for (var i = 0; i < lines.length; i++) {
    final text = _stripYamlComment(lines[i]);
    final kv = _splitYamlKey(text);
    if (kv == null) {
      continue;
    }
    final key = kv.$1.toLowerCase();
    final fileCode = _workflowFileKeys[key];
    if (fileCode != null) {
      out.add(RawSite(
        code: fileCode,
        path: path,
        line: i + 1,
        locator: key,
        value: kv.$2.trim(),
        forcedReason: 'points-elsewhere',
      ));
      continue;
    }
    final code = _workflowKeys[key];
    if (code == null) {
      continue;
    }
    var v = kv.$2.trim();
    if (v.isEmpty) {
      final items = _readBlockList(lines, i + 1, _indentOf(text));
      if (items.isNotEmpty) {
        v = '[${items.join(', ')}]';
      }
    }
    if (v.isEmpty) {
      continue;
    }
    out.add(RawSite(code: code, path: path, line: i + 1, locator: key, value: v));
  }
  return out;
}

List<String> _readBlockList(List<String> lines, int from, int keyIndent) {
  final items = <String>[];
  for (var i = from; i < lines.length; i++) {
    final text = _stripYamlComment(lines[i]);
    if (text.trim().isEmpty) {
      continue;
    }
    if (_indentOf(text) <= keyIndent) {
      break;
    }
    var item = text.trim();
    if (!item.startsWith('- ') && item != '-') {
      break;
    }
    item = item.substring(1).trim();
    if (item.isNotEmpty) {
      items.add(item);
    }
  }
  return items;
}

int _indentOf(String line) {
  var n = 0;
  for (final c in line.split('')) {
    if (c != ' ' && c != '\t') {
      break;
    }
    n++;
  }
  return n;
}

(String, String)? _splitYamlKey(String line) {
  var text = line.trim();
  if (text.isEmpty || text.startsWith('#')) {
    return null;
  }
  if (text.startsWith('- ')) {
    text = text.substring(2).trim();
  }
  final colon = text.indexOf(':');
  if (colon <= 0) {
    return null;
  }
  var key = text.substring(0, colon).trim();
  key = _trimOuterQuotes(key);
  if (key.isEmpty || RegExp(r'[ \t{}\[\]]').hasMatch(key)) {
    return null;
  }
  return (key, text.substring(colon + 1));
}

/// Removes a trailing comment. A `#` that is not preceded by a space is part of
/// the value, which is how YAML reads it.
String _stripYamlComment(String line) {
  var quote = '';
  var prev = '';
  final chars = line.split('');
  for (var i = 0; i < chars.length; i++) {
    final c = chars[i];
    if (quote.isNotEmpty) {
      if (c == quote) {
        quote = '';
      }
    } else if (c == '"' || c == "'") {
      quote = c;
    } else if (c == '#' && (i == 0 || prev == ' ' || prev == '\t')) {
      return line.substring(0, i);
    }
    prev = c;
  }
  return line;
}

/// Removes a `#` comment, which is how TOML, a Dockerfile and .tool-versions
/// all spell one.
String _stripHash(String line) {
  var quote = '';
  final chars = line.split('');
  for (var i = 0; i < chars.length; i++) {
    final c = chars[i];
    if (quote.isNotEmpty) {
      if (c == quote) {
        quote = '';
      }
    } else if (c == '"' || c == "'") {
      quote = c;
    } else if (c == '#') {
      return line.substring(0, i);
    }
  }
  return line;
}

(String, String)? _splitAssignment(String line) {
  final text = line.trim();
  if (text.isEmpty) {
    return null;
  }
  var i = -1;
  for (final ch in <String>['=', ':']) {
    final at = text.indexOf(ch);
    if (at > 0 && (i < 0 || at < i)) {
      i = at;
    }
  }
  if (i <= 0) {
    return null;
  }
  final key = text.substring(0, i).trim();
  if (key.isEmpty || RegExp(r'[ \t]').hasMatch(key)) {
    return null;
  }
  return (key, text.substring(i + 1).trim());
}
