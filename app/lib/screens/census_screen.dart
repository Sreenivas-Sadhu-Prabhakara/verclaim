import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../data/demo_seed.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/row_card.dart';

/// Take a census: paste a bundle of files, get the table.
///
/// The bundle format is what `head` prints for more than one file, so the
/// command that produces it is one a reader already has. The screen says so
/// rather than inventing a format and hoping.
class CensusScreen extends StatefulWidget {
  const CensusScreen({
    required this.client,
    required this.catalogueRevision,
    required this.onSaved,
    super.key,
  });

  final ApiClient client;

  /// Bumped whenever the catalogue or a setting is written. The screen watches
  /// it and clears any census on screen, so a table is never left standing
  /// under a catalogue that has since changed.
  final int catalogueRevision;

  final VoidCallback onSaved;

  @override
  State<CensusScreen> createState() => _CensusScreenState();
}

class _CensusScreenState extends State<CensusScreen> {
  final TextEditingController _bundle = TextEditingController();
  final TextEditingController _label = TextEditingController(text: 'my repository');
  final TextEditingController _reference = TextEditingController();

  Census? _census;
  String? _error;
  Map<String, String> _fieldErrors = <String, String>{};
  bool _busy = false;
  String? _savedMessage;

  @override
  void didUpdateWidget(CensusScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.catalogueRevision != widget.catalogueRevision && _census != null) {
      setState(() {
        _census = null;
        _savedMessage = null;
      });
    }
  }

  @override
  void dispose() {
    _bundle.dispose();
    _label.dispose();
    _reference.dispose();
    super.dispose();
  }

  Future<void> _run() async {
    setState(() {
      _busy = true;
      _error = null;
      _fieldErrors = <String, String>{};
      _savedMessage = null;
    });
    try {
      final census = await widget.client.census(
        rootLabel: _label.text,
        bundle: _bundle.text,
      );
      if (!mounted) {
        return;
      }
      setState(() => _census = census);
    } on ApiException catch (e) {
      if (!mounted) {
        return;
      }
      setState(() {
        _census = null;
        _fieldErrors = e.fieldErrors;
        _error = e.toString();
      });
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  Future<void> _save() async {
    setState(() {
      _busy = true;
      _error = null;
      _fieldErrors = <String, String>{};
      _savedMessage = null;
    });
    final now = DateTime.now();
    final date = '${now.year.toString().padLeft(4, '0')}-'
        '${now.month.toString().padLeft(2, '0')}-'
        '${now.day.toString().padLeft(2, '0')}';
    try {
      final saved = await widget.client.createCensus(CensusDraft(
        reference: _reference.text,
        title: _label.text,
        rootLabel: _label.text,
        takenOn: date,
        bundle: _bundle.text,
      ));
      if (!mounted) {
        return;
      }
      setState(() => _savedMessage = 'Kept as ${saved.reference}.');
      widget.onSaved();
    } on ApiException catch (e) {
      if (!mounted) {
        return;
      }
      setState(() {
        _fieldErrors = e.fieldErrors;
        _error = e.toString();
      });
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  void _loadSample() {
    setState(() {
      _bundle.text = demoBundle;
      _label.text = demoRootLabel;
      _census = null;
      _savedMessage = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 16, 16, 40),
      children: <Widget>[
        Text('Take a census',
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                  fontWeight: FontWeight.w700,
                  color: palette.onSurface,
                )),
        const SizedBox(height: 4),
        Text(
          'Every place your repository declares a version of Node.js, Python or Go, '
          'in one table, each row stated against one declaration per group.',
          style: TextStyle(color: palette.mutedText),
        ),
        const SizedBox(height: 14),
        Container(
          padding: const EdgeInsets.all(12),
          decoration: BoxDecoration(
            color: palette.codeBackground,
            border: Border.all(color: palette.border),
            borderRadius: BorderRadius.circular(8),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text('Make a bundle with a command you already have:',
                  style: TextStyle(color: palette.mutedText, fontSize: 13)),
              const SizedBox(height: 6),
              SelectableText(
                r'head -n 2000 .nvmrc package.json go.mod pyproject.toml '
                r'Dockerfile .github/workflows/*.yml',
                style: quotedLineStyle.copyWith(color: palette.codeText),
              ),
              const SizedBox(height: 6),
              Text(
                'Paste what it prints below. The command line takes a directory '
                'instead and walks it for you.',
                style: TextStyle(color: palette.mutedText, fontSize: 13),
              ),
            ],
          ),
        ),
        const SizedBox(height: 14),
        TextField(
          key: const Key('label-field'),
          controller: _label,
          decoration: InputDecoration(
            labelText: 'What this is a census of',
            errorText: _fieldErrors['rootLabel'],
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          key: const Key('bundle-field'),
          controller: _bundle,
          minLines: 8,
          maxLines: 18,
          style: quotedLineStyle,
          decoration: InputDecoration(
            labelText: 'The bundle',
            hintText: '==> .nvmrc <==\n22.9.0',
            alignLabelWithHint: true,
            errorText: _fieldErrors['bundle'],
          ),
        ),
        const SizedBox(height: 12),
        Wrap(
          spacing: 12,
          runSpacing: 8,
          children: <Widget>[
            FilledButton(
              key: const Key('census-button'),
              onPressed: _busy ? null : _run,
              child: const Text('Take the census'),
            ),
            OutlinedButton(
              key: const Key('sample-button'),
              onPressed: _busy ? null : _loadSample,
              child: const Text('Load the sample repository'),
            ),
          ],
        ),
        if (_error != null) ErrorPanel(message: _error!),
        if (_census != null) ...<Widget>[
          const SizedBox(height: 18),
          _summary(palette, _census!),
          const SizedBox(height: 10),
          ..._groupedRows(palette, _census!),
          const SizedBox(height: 18),
          _keepIt(palette),
        ],
      ],
    );
  }

  Widget _summary(AppPalette palette, Census census) {
    if (census.nothingDeclared) {
      return Card(
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text('No file here declares a version of Node.js, Python or Go.',
                  style: TextStyle(
                      color: palette.onSurface, fontWeight: FontWeight.w700, fontSize: 16)),
              const SizedBox(height: 6),
              Text(
                '${census.filesRead} of ${census.filesOffered} files were read against '
                '${census.sitesConsidered} catalogue entries. Nothing was compared, so '
                'nothing here says your versions agree.',
                style: TextStyle(color: palette.mutedText),
              ),
            ],
          ),
        ),
      );
    }

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(
              '${census.rows.length} assertions in ${census.filesRead} files',
              key: const Key('census-summary'),
              style: figureStyle.copyWith(fontSize: 17, color: palette.onSurface),
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 14,
              runSpacing: 4,
              children: <Widget>[
                for (final s in allSeverities)
                  if (census.countAt(s) > 0)
                    Text('${census.countAt(s)} ${s.label}',
                        style: TextStyle(
                            color: RowCard.levelColour(palette, s),
                            fontWeight: FontWeight.w600,
                            fontSize: 13)),
              ],
            ),
            if (census.undecidedReasons.isNotEmpty) ...<Widget>[
              const SizedBox(height: 6),
              Text(
                'Undecided: ${census.undecidedReasons.map((r) => '${r.count} ${r.reason.wire}').join('; ')}. '
                'Nothing here is guessed at.',
                style: TextStyle(color: palette.mutedText, fontSize: 13),
              ),
            ],
            if (census.coverage.isNotEmpty) ...<Widget>[
              const SizedBox(height: 10),
              for (final c in census.coverage)
                Padding(
                  padding: const EdgeInsets.only(bottom: 2),
                  child: Text(c.text,
                      style: TextStyle(color: palette.onSurface, fontSize: 13)),
                ),
            ],
            if (census.truncated) ...<Widget>[
              const SizedBox(height: 8),
              Text(
                'The table stops at ${census.truncatedAt} rows, which is where the '
                'setting is. There are more.',
                style: TextStyle(color: palette.noticeText, fontSize: 13),
              ),
            ],
            for (final path in census.filesTooLarge)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  '$path was not read: it is over the size setting, so nothing here '
                  'is about it.',
                  style: TextStyle(color: palette.noticeText, fontSize: 13),
                ),
              ),
            for (final path in census.filesPartlyRead)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  '$path is not valid JSON: it was read only as far as the syntax '
                  'holds, so anything after that point is not in this census.',
                  style: TextStyle(color: palette.noticeText, fontSize: 13),
                ),
              ),
            if (census.sitesWithoutCatalogueEntry > 0)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  '${census.sitesWithoutCatalogueEntry} declaration(s) were found and '
                  'dropped: the catalogue has no active entry for them.',
                  style: TextStyle(color: palette.noticeText, fontSize: 13),
                ),
              ),
          ],
        ),
      ),
    );
  }

  List<Widget> _groupedRows(AppPalette palette, Census census) {
    final out = <Widget>[];
    var lastGroup = '';
    for (final row in census.rows) {
      if (row.group != lastGroup) {
        lastGroup = row.group;
        out.add(Padding(
          padding: const EdgeInsets.fromLTRB(2, 14, 2, 4),
          child: Text(_groupHeader(census, row.group),
              style: TextStyle(
                  color: palette.primary, fontWeight: FontWeight.w700, fontSize: 14)),
        ));
      }
      out.add(RowCard(row: row));
    }
    return out;
  }

  String _groupHeader(Census census, String group) {
    for (final a in census.anchors) {
      if (a.group == group) {
        return '$group — anchor ${a.path}:${a.line} = ${a.normalised} '
            '(${a.siteCode}, ${a.kind.label})';
      }
    }
    return '$group — no resolved declaration to anchor on';
  }

  Widget _keepIt(AppPalette palette) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text('Keep this census',
                style: TextStyle(
                    color: palette.onSurface, fontWeight: FontWeight.w700, fontSize: 15)),
            const SizedBox(height: 4),
            Text(
              'A kept census is a snapshot: it holds the bundle it was made from and '
              'the words the catalogue had on the day.',
              style: TextStyle(color: palette.mutedText, fontSize: 13),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('reference-field'),
              controller: _reference,
              decoration: InputDecoration(
                labelText: 'A reference to find it again',
                helperText: '$sampleReferencePrefix is reserved for the made-up sample.',
                errorText: _fieldErrors['reference'],
              ),
            ),
            const SizedBox(height: 10),
            FilledButton(
              key: const Key('save-button'),
              onPressed: _busy ? null : _save,
              child: const Text('Keep it'),
            ),
            if (_savedMessage != null)
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Text(_savedMessage!, style: TextStyle(color: palette.agreedText)),
              ),
          ],
        ),
      ),
    );
  }
}
