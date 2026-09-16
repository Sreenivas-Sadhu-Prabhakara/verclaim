import 'package:flutter/material.dart';

import '../domain/models.dart';
import '../theme.dart';

/// The marker that says whether a value is still a shipped default or somebody's
/// own.
///
/// Every screen that shows a reference-seeded value renders it. Without it a
/// reader cannot tell a figure this app chose from one they chose, and the
/// difference is the whole of the provenance rule.
class ProvenanceChip extends StatelessWidget {
  const ProvenanceChip({required this.source, super.key});

  final Source source;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final isDefault = source.isDefault;
    final background =
        isDefault ? palette.defaultChipBackground : palette.ownChipBackground;
    final foreground = isDefault ? palette.defaultChipText : palette.ownChipText;
    final text = isDefault ? 'editable default, uncited' : 'your own';

    return Semantics(
      label: isDefault
          ? 'This value is an editable default with no citation.'
          : 'This value is yours; no update will overwrite it.',
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
        decoration: BoxDecoration(
          color: background,
          border: Border.all(color: foreground),
          borderRadius: BorderRadius.circular(999),
        ),
        child: Text(
          text,
          style: TextStyle(
            color: foreground,
            fontSize: 11,
            fontWeight: FontWeight.w700,
            letterSpacing: 0.4,
          ),
        ),
      ),
    );
  }
}

/// The banner that stays up while any made-up census is on screen.
///
/// A sample presented as real is the false-landing-page defect, so the marker
/// is in the data and this reads it: it is shown for a census whose reference
/// carries [sampleReferencePrefix], and a census somebody saves themselves can
/// never be given that prefix.
class SampleBanner extends StatelessWidget {
  const SampleBanner({required this.message, super.key});

  final String message;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      margin: const EdgeInsets.only(bottom: 10),
      decoration: BoxDecoration(
        color: palette.sampleBannerBackground,
        border: Border.all(color: palette.sampleBannerText),
        borderRadius: BorderRadius.circular(8),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text('SAMPLE',
              style: TextStyle(
                color: palette.sampleBannerText,
                fontWeight: FontWeight.w800,
                letterSpacing: 0.6,
              )),
          const SizedBox(width: 10),
          Expanded(
            child: Text(message, style: TextStyle(color: palette.sampleBannerText)),
          ),
        ],
      ),
    );
  }
}
