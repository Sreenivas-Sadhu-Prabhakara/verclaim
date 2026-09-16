import 'package:flutter/material.dart';

import '../domain/models.dart';
import '../theme.dart';

/// One row of the census, as a card with the level rail down its left edge.
///
/// Everything a reader needs to act on the row is on it: where it was written,
/// what it says, what that resolves to, how it stands to its group's anchor,
/// and what it does not settle. Nothing here is a summary of a row elsewhere.
class RowCard extends StatelessWidget {
  const RowCard({required this.row, super.key});

  final CensusRow row;

  /// The colour of the level rail, which is also the colour of the level's
  /// word. Both are in the contrast list.
  static Color levelColour(AppPalette palette, Severity severity) {
    switch (severity) {
      case Severity.contradiction:
        return palette.conflictText;
      case Severity.drift:
        return palette.driftText;
      case Severity.undecided:
        return palette.undecidedText;
      case Severity.agreed:
        return palette.agreedText;
      case Severity.outside:
        return palette.noticeText;
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final colour = levelColour(palette, row.severity);
    final at = row.at;

    return Card(
      key: Key('row-${row.rowNo}'),
      // IntrinsicHeight, because the level rail is the one visual idea and it
      // has to run the whole height of the card. A stretched Row inside a list
      // has no height to stretch to without it.
      child: IntrinsicHeight(
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Container(width: 5, color: colour),
            Expanded(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(12, 10, 12, 12),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Wrap(
                      spacing: 10,
                      runSpacing: 4,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: <Widget>[
                        Text(
                          row.severity.short,
                          style: TextStyle(
                            color: colour,
                            fontWeight: FontWeight.w800,
                            letterSpacing: 0.5,
                          ),
                        ),
                        Text(
                          row.siteCode,
                          style: TextStyle(
                            color: palette.mutedText,
                            fontWeight: FontWeight.w600,
                            fontSize: 12.5,
                          ),
                        ),
                        Text(
                          '(${row.kind.label})',
                          style: TextStyle(color: palette.mutedText, fontSize: 12.5),
                        ),
                        if (row.tool.isNotEmpty)
                          Text(
                            'tool: ${row.tool}',
                            style: TextStyle(color: palette.mutedText, fontSize: 12.5),
                          ),
                      ],
                    ),
                    const SizedBox(height: 6),
                    Text(
                      row.normalised.isEmpty ? 'no version could be read' : row.normalised,
                      style: figureStyle.copyWith(
                        fontSize: 16,
                        color: row.normalised.isEmpty ? palette.mutedText : palette.onSurface,
                      ),
                    ),
                    const SizedBox(height: 8),
                    _quoted(palette, at, row.rawValue),
                    const SizedBox(height: 8),
                    Text(row.note, style: TextStyle(color: palette.onSurface, fontSize: 13.5)),
                    if (row.undecidedReason != UndecidedReason.none) ...<Widget>[
                      const SizedBox(height: 4),
                      Text(
                        'undecided: ${row.undecidedReason.wire}',
                        style: TextStyle(color: palette.undecidedText, fontSize: 12.5),
                      ),
                    ],
                    const SizedBox(height: 8),
                    Text(
                      'What this row does not settle',
                      style: TextStyle(
                        color: palette.mutedText,
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                        letterSpacing: 0.4,
                      ),
                    ),
                    const SizedBox(height: 2),
                    Text(row.leavesOpen, style: TextStyle(color: palette.mutedText, fontSize: 13)),
                    if (row.fileCount > 1) ...<Widget>[
                      const SizedBox(height: 8),
                      Text(
                        'The same assertion is written in ${row.fileCount} files: '
                        '${row.occurrences.map((o) => '${o.path}:${o.line}').join(', ')}',
                        style: TextStyle(color: palette.mutedText, fontSize: 12.5),
                      ),
                    ],
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _quoted(AppPalette palette, Occurrence at, String value) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: palette.codeBackground,
        border: Border.all(color: palette.border),
        borderRadius: BorderRadius.circular(6),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            '${at.path}:${at.line}  ${at.locator}',
            style: quotedLineStyle.copyWith(color: palette.gutterText, fontSize: 12),
          ),
          const SizedBox(height: 2),
          Text(value, style: quotedLineStyle.copyWith(color: palette.codeText)),
        ],
      ),
    );
  }
}
