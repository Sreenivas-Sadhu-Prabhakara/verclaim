import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/provenance_chip.dart';
import '../widgets/row_card.dart';

/// The censuses that were kept.
///
/// A kept census is a snapshot: it holds the bundle it was made from and the
/// words the catalogue had on the day, so editing the catalogue changes what
/// the next census says and never what an old one said.
class KeptScreen extends StatefulWidget {
  const KeptScreen({required this.client, required this.revision, super.key});

  final ApiClient client;

  /// Bumped whenever a census is kept, so the list reloads.
  final int revision;

  @override
  State<KeptScreen> createState() => _KeptScreenState();
}

class _KeptScreenState extends State<KeptScreen> {
  List<SavedCensus> _list = const <SavedCensus>[];
  SavedCensus? _open;
  String? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(KeptScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.revision != widget.revision) {
      _load();
    }
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final list = await widget.client.listCensuses();
      if (!mounted) {
        return;
      }
      setState(() {
        _list = list;
        _open = null;
      });
    } on ApiException catch (e) {
      if (!mounted) {
        return;
      }
      setState(() => _error = e.toString());
    } finally {
      if (mounted) {
        setState(() => _loading = false);
      }
    }
  }

  Future<void> _openOne(SavedCensus summary) async {
    try {
      final full = await widget.client.getCensus(summary.id);
      if (!mounted) {
        return;
      }
      setState(() => _open = full);
    } on ApiException catch (e) {
      if (!mounted) {
        return;
      }
      setState(() => _error = e.toString());
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    final anySample = _list.any((c) => c.isSample);
    final open = _open;

    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 16, 16, 40),
      children: <Widget>[
        Text('Kept censuses',
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                  fontWeight: FontWeight.w700,
                  color: palette.onSurface,
                )),
        const SizedBox(height: 8),
        if (anySample)
          const SampleBanner(
            message: 'A census below is made up. Its repository does not exist, and the '
                'rows in it are what this app produced for a bundle written for this page.',
          ),
        if (_error != null) ErrorPanel(message: _error!),
        if (_list.isEmpty)
          Card(
            child: Padding(
              padding: const EdgeInsets.all(14),
              child: Text('Nothing kept yet.',
                  style: TextStyle(color: palette.mutedText)),
            ),
          ),
        for (final c in _list) _summaryCard(palette, c),
        if (open != null) ...<Widget>[
          const SizedBox(height: 18),
          Text('${open.reference} — ${open.title}',
              style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w700,
                    color: palette.onSurface,
                  )),
          const SizedBox(height: 4),
          Text(
            'Taken on ${open.takenOn} over ${open.fileCount} files of ${open.rootLabel}.',
            style: TextStyle(color: palette.mutedText),
          ),
          const SizedBox(height: 10),
          for (final row in open.rows) RowCard(row: row),
        ],
      ],
    );
  }

  Widget _summaryCard(AppPalette palette, SavedCensus c) {
    return Card(
      key: Key('kept-${c.reference}'),
      child: InkWell(
        onTap: () => _openOne(c),
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Row(
                children: <Widget>[
                  Expanded(
                    child: Text('${c.reference} — ${c.title}',
                        style: TextStyle(
                            color: palette.onSurface,
                            fontWeight: FontWeight.w700,
                            fontSize: 15)),
                  ),
                  if (c.isSample)
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                      decoration: BoxDecoration(
                        color: palette.sampleBannerBackground,
                        border: Border.all(color: palette.sampleBannerText),
                        borderRadius: BorderRadius.circular(999),
                      ),
                      child: Text('SAMPLE',
                          style: TextStyle(
                              color: palette.sampleBannerText,
                              fontSize: 11,
                              fontWeight: FontWeight.w800,
                              letterSpacing: 0.5)),
                    ),
                ],
              ),
              const SizedBox(height: 4),
              Text('${c.rootLabel} · ${c.takenOn} · ${c.fileCount} files',
                  style: TextStyle(color: palette.mutedText, fontSize: 13)),
              const SizedBox(height: 8),
              Wrap(
                spacing: 14,
                runSpacing: 4,
                children: <Widget>[
                  Text('${c.rowCount} assertions',
                      style: figureStyle.copyWith(color: palette.onSurface, fontSize: 13)),
                  Text('${c.contradictionCount} cannot both hold',
                      style: TextStyle(color: palette.conflictText, fontSize: 13)),
                  Text('${c.driftCount} disagree with the anchor',
                      style: TextStyle(color: palette.driftText, fontSize: 13)),
                  Text('${c.undecidedCount} not resolvable',
                      style: TextStyle(color: palette.undecidedText, fontSize: 13)),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
