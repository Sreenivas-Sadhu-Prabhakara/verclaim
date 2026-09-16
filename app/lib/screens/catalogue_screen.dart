import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/provenance_chip.dart';

/// The catalogue: every place this app knows a repository can declare a
/// version, and what kind of assertion each place makes.
///
/// It is the product, and it is editable. Change an entry's kind and it is
/// compared against something else; change its rank and the rest of its group
/// is stated against a different declaration; switch it off and its rows stop
/// appearing on the next census. Every write marks the row as yours, for good.
class CatalogueScreen extends StatefulWidget {
  const CatalogueScreen({required this.client, required this.onChanged, super.key});

  final ApiClient client;
  final VoidCallback onChanged;

  @override
  State<CatalogueScreen> createState() => _CatalogueScreenState();
}

class _CatalogueScreenState extends State<CatalogueScreen> {
  List<Site> _sites = const <Site>[];
  List<Setting> _settings = const <Setting>[];
  String? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final sites = await widget.client.listSites(includeRetired: true);
      final settings = await widget.client.listSettings();
      if (!mounted) {
        return;
      }
      setState(() {
        _sites = sites;
        _settings = settings;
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

  Future<void> _toggle(Site site) async {
    try {
      final updated = await widget.client.setSiteActive(site.code, active: !site.active);
      if (!mounted) {
        return;
      }
      setState(() {
        _sites = _sites.map((s) => s.code == updated.code ? updated : s).toList();
      });
      widget.onChanged();
    } on ApiException catch (e) {
      if (!mounted) {
        return;
      }
      setState(() => _error = e.toString());
    }
  }

  Future<void> _setRank(Site site, int rank) async {
    try {
      final updated = await widget.client.updateSite(
        site.code,
        SiteUpdate(
          ecosystem: site.ecosystem,
          kind: site.kind,
          title: site.title,
          locator: site.locator,
          leavesOpen: site.leavesOpen,
          anchorRank: rank,
        ),
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _sites = _sites.map((s) => s.code == updated.code ? updated : s).toList();
      });
      widget.onChanged();
    } on ApiException catch (e) {
      if (!mounted) {
        return;
      }
      setState(() => _error = e.toString());
    }
  }

  Future<void> _setSetting(Setting setting, int value) async {
    try {
      final updated = await widget.client.updateSetting(setting.key, value);
      if (!mounted) {
        return;
      }
      setState(() {
        _settings = _settings.map((s) => s.key == updated.key ? updated : s).toList();
      });
      widget.onChanged();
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
    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 16, 16, 40),
      children: <Widget>[
        Text('The catalogue',
            style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                  fontWeight: FontWeight.w700,
                  color: palette.onSurface,
                )),
        const SizedBox(height: 4),
        Text(
          'Every place this app knows a version can be declared, and what kind of '
          'assertion each place makes. Nothing here is cited: every row is an '
          'editable default, and a row you change is yours from then on.',
          style: TextStyle(color: palette.mutedText),
        ),
        if (_error != null) ErrorPanel(message: _error!),
        const SizedBox(height: 14),
        for (final ecosystem in allEcosystems) ...<Widget>[
          Padding(
            padding: const EdgeInsets.fromLTRB(2, 10, 2, 4),
            child: Text(ecosystem.label,
                style: TextStyle(
                    color: palette.primary, fontWeight: FontWeight.w700, fontSize: 15)),
          ),
          for (final site in _sites.where((s) => s.ecosystem == ecosystem)) _siteCard(palette, site),
        ],
        const SizedBox(height: 18),
        Text('Settings',
            style: Theme.of(context).textTheme.titleMedium?.copyWith(
                  fontWeight: FontWeight.w700,
                  color: palette.onSurface,
                )),
        const SizedBox(height: 4),
        Text(
          'Four round numbers that keep a census readable and bound what this app '
          'holds in memory. They are drawn from nothing.',
          style: TextStyle(color: palette.mutedText),
        ),
        for (final setting in _settings) _settingCard(palette, setting),
      ],
    );
  }

  Widget _siteCard(AppPalette palette, Site site) {
    return Card(
      key: Key('site-${site.code}'),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Expanded(
                  child: Text(site.title,
                      style: TextStyle(
                          color: site.active ? palette.onSurface : palette.mutedText,
                          fontWeight: FontWeight.w700,
                          fontSize: 15)),
                ),
                ProvenanceChip(source: site.source),
              ],
            ),
            const SizedBox(height: 4),
            Wrap(
              spacing: 10,
              runSpacing: 2,
              children: <Widget>[
                Text(site.code,
                    style: TextStyle(color: palette.mutedText, fontSize: 12.5)),
                Text(site.kind.label,
                    style: TextStyle(color: palette.mutedText, fontSize: 12.5)),
                Text(site.locator,
                    style: TextStyle(color: palette.mutedText, fontSize: 12.5)),
                if (!site.recognised)
                  Text('this app does not recognise its classification',
                      style: TextStyle(color: palette.noticeText, fontSize: 12.5)),
              ],
            ),
            const SizedBox(height: 8),
            Text('What a row from here does not settle',
                style: TextStyle(
                    color: palette.mutedText,
                    fontSize: 11.5,
                    fontWeight: FontWeight.w700,
                    letterSpacing: 0.4)),
            const SizedBox(height: 2),
            Text(site.leavesOpen, style: TextStyle(color: palette.mutedText, fontSize: 13)),
            const SizedBox(height: 10),
            Row(
              children: <Widget>[
                Text('Anchor rank',
                    style: TextStyle(color: palette.mutedText, fontSize: 13)),
                const SizedBox(width: 8),
                IconButton(
                  key: Key('rank-down-${site.code}'),
                  tooltip: 'More authoritative',
                  onPressed:
                      site.anchorRank <= 1 ? null : () => _setRank(site, site.anchorRank - 1),
                  icon: const Icon(Icons.keyboard_arrow_up, size: 20),
                ),
                Text('${site.anchorRank}',
                    style: figureStyle.copyWith(color: palette.onSurface)),
                IconButton(
                  key: Key('rank-up-${site.code}'),
                  tooltip: 'Less authoritative',
                  onPressed: site.anchorRank >= 999
                      ? null
                      : () => _setRank(site, site.anchorRank + 1),
                  icon: const Icon(Icons.keyboard_arrow_down, size: 20),
                ),
                const Spacer(),
                Switch(
                  key: Key('active-${site.code}'),
                  value: site.active,
                  onChanged: (_) => _toggle(site),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Widget _settingCard(AppPalette palette, Setting setting) {
    final controller = TextEditingController(text: '${setting.valueInt}');
    return Card(
      key: Key('setting-${setting.key}'),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Row(
              children: <Widget>[
                Expanded(
                  child: Text(setting.label,
                      style: TextStyle(
                          color: palette.onSurface, fontWeight: FontWeight.w700, fontSize: 14)),
                ),
                ProvenanceChip(source: setting.source),
              ],
            ),
            const SizedBox(height: 8),
            Row(
              children: <Widget>[
                SizedBox(
                  width: 160,
                  child: TextField(
                    key: Key('setting-field-${setting.key}'),
                    controller: controller,
                    keyboardType: TextInputType.number,
                    style: figureStyle.copyWith(color: palette.onSurface),
                    decoration: InputDecoration(suffixText: setting.unit),
                    onSubmitted: (text) {
                      final value = int.tryParse(text.trim());
                      if (value != null) {
                        _setSetting(setting, value);
                      }
                    },
                  ),
                ),
                const SizedBox(width: 12),
                OutlinedButton(
                  key: Key('setting-save-${setting.key}'),
                  onPressed: () {
                    final value = int.tryParse(controller.text.trim());
                    if (value != null) {
                      _setSetting(setting, value);
                    }
                  },
                  child: const Text('Use this'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
