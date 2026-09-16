import 'dart:math' as math;

import 'package:flutter/material.dart';

/// The one theme file. Light and dark are built from the same palette class, so
/// a colour that exists in one exists in the other and neither can quietly fall
/// behind.
///
/// No contrast ratio is written down anywhere in this app. The pairings below
/// are the input to [contrastRatio], and test/theme_contrast_test.dart computes
/// each one and asserts it against its threshold -- a hand-authored ratio is a
/// claim, a computed one is a fact.
///
/// The one visual idea is the census table: a ledger of declarations with a
/// coloured rail down its left edge saying how each row stands to its anchor.
/// That is why there are four level colours and a rail foreground, rather than
/// one flat accent.
class AppPalette {
  const AppPalette({
    required this.brightness,
    required this.background,
    required this.surface,
    required this.onSurface,
    required this.mutedText,
    required this.primary,
    required this.onPrimary,
    required this.defaultChipBackground,
    required this.defaultChipText,
    required this.ownChipBackground,
    required this.ownChipText,
    required this.sampleBannerBackground,
    required this.sampleBannerText,
    required this.codeBackground,
    required this.codeText,
    required this.gutterText,
    required this.conflictText,
    required this.driftText,
    required this.undecidedText,
    required this.agreedText,
    required this.noticeText,
    required this.errorText,
    required this.border,
  });

  final Brightness brightness;
  final Color background;
  final Color surface;

  /// Body text on [surface] and on [background].
  final Color onSurface;

  /// Secondary text: captions, the catalogue code, the locator.
  final Color mutedText;
  final Color primary;
  final Color onPrimary;

  /// The chip on a catalogue row that is still exactly as this app shipped it.
  final Color defaultChipBackground;
  final Color defaultChipText;

  /// The chip on a catalogue row somebody has changed.
  final Color ownChipBackground;
  final Color ownChipText;

  /// The banner that stays up while sample censuses are on screen.
  final Color sampleBannerBackground;
  final Color sampleBannerText;

  /// The declaration as written, and the path beside it.
  final Color codeBackground;
  final Color codeText;
  final Color gutterText;

  /// The four levels. They are the rail down the left edge of every row, and
  /// each one is also used as text, so each one clears the body threshold.
  final Color conflictText;
  final Color driftText;
  final Color undecidedText;
  final Color agreedText;

  /// The note on a census that is not the whole story: a file over the size
  /// limit, a table cut at the row cap.
  final Color noticeText;
  final Color errorText;

  /// Input outlines and dividers: a UI boundary, not text.
  final Color border;
}

/// The light palette.
const AppPalette lightPalette = AppPalette(
  brightness: Brightness.light,
  background: Color(0xFFF2F5F4),
  surface: Color(0xFFFFFFFF),
  onSurface: Color(0xFF16201F),
  mutedText: Color(0xFF52605E),
  primary: Color(0xFF0B5C55),
  onPrimary: Color(0xFFFFFFFF),
  defaultChipBackground: Color(0xFFDCE9E7),
  defaultChipText: Color(0xFF0A4F49),
  ownChipBackground: Color(0xFFE4E3F3),
  ownChipText: Color(0xFF3B3480),
  sampleBannerBackground: Color(0xFFFCE9CE),
  sampleBannerText: Color(0xFF6A3B02),
  codeBackground: Color(0xFFEDF1F0),
  codeText: Color(0xFF1B2524),
  gutterText: Color(0xFF55625F),
  conflictText: Color(0xFF99182A),
  driftText: Color(0xFF7A4600),
  undecidedText: Color(0xFF474A80),
  agreedText: Color(0xFF125A33),
  noticeText: Color(0xFF7A4600),
  errorText: Color(0xFF9B1C1C),
  border: Color(0xFF788683),
);

/// The dark palette. Same names, same roles, independently checked.
const AppPalette darkPalette = AppPalette(
  brightness: Brightness.dark,
  background: Color(0xFF111817),
  surface: Color(0xFF1A2322),
  onSurface: Color(0xFFE9EFEE),
  mutedText: Color(0xFFAEBCB9),
  primary: Color(0xFF6FD2C2),
  onPrimary: Color(0xFF09211E),
  defaultChipBackground: Color(0xFF17322E),
  defaultChipText: Color(0xFF9EDDD2),
  ownChipBackground: Color(0xFF262450),
  ownChipText: Color(0xFFC6C2F2),
  sampleBannerBackground: Color(0xFF3A2A16),
  sampleBannerText: Color(0xFFF3C592),
  codeBackground: Color(0xFF0E1615),
  codeText: Color(0xFFDFE7E6),
  gutterText: Color(0xFFA5B3B0),
  conflictText: Color(0xFFF49A9F),
  driftText: Color(0xFFEFBE86),
  undecidedText: Color(0xFFB2B4EE),
  agreedText: Color(0xFF8ED6A5),
  noticeText: Color(0xFFEFBE86),
  errorText: Color(0xFFF2A0A0),
  border: Color(0xFF697A77),
);

/// One foreground/background pairing the theme actually renders, with the WCAG
/// threshold it has to clear. The contrast test walks this list for both
/// palettes; adding a colour to the theme without adding it here is the one way
/// to escape the check, so every new pairing goes in.
class ContrastPairing {
  const ContrastPairing(
    this.name,
    this.foreground,
    this.background,
    this.minimumRatio,
  );

  final String name;
  final Color foreground;
  final Color background;

  /// 4.5 for body text, 3.0 for large text and for UI boundaries.
  final double minimumRatio;
}

/// Threshold for ordinary text.
const double wcagAaBodyText = 4.5;

/// Threshold for large text and for non-text UI boundaries.
const double wcagAaLargeTextOrUi = 3.0;

/// Every pairing [palette] renders.
List<ContrastPairing> contrastPairings(AppPalette palette) => <ContrastPairing>[
      ContrastPairing('body on surface', palette.onSurface, palette.surface, wcagAaBodyText),
      ContrastPairing(
          'body on background', palette.onSurface, palette.background, wcagAaBodyText),
      ContrastPairing('muted on surface', palette.mutedText, palette.surface, wcagAaBodyText),
      ContrastPairing(
          'muted on background', palette.mutedText, palette.background, wcagAaBodyText),
      ContrastPairing('primary on surface', palette.primary, palette.surface, wcagAaBodyText),
      ContrastPairing(
          'primary on background', palette.primary, palette.background, wcagAaBodyText),
      ContrastPairing(
          'on-primary on primary', palette.onPrimary, palette.primary, wcagAaBodyText),
      ContrastPairing('default chip text', palette.defaultChipText,
          palette.defaultChipBackground, wcagAaBodyText),
      ContrastPairing(
          'own chip text', palette.ownChipText, palette.ownChipBackground, wcagAaBodyText),
      ContrastPairing('sample banner text', palette.sampleBannerText,
          palette.sampleBannerBackground, wcagAaBodyText),
      ContrastPairing('declaration on the code surface', palette.codeText,
          palette.codeBackground, wcagAaBodyText),
      ContrastPairing('path on the code surface', palette.gutterText, palette.codeBackground,
          wcagAaBodyText),
      ContrastPairing(
          'conflict on surface', palette.conflictText, palette.surface, wcagAaBodyText),
      ContrastPairing('drift on surface', palette.driftText, palette.surface, wcagAaBodyText),
      ContrastPairing(
          'undecided on surface', palette.undecidedText, palette.surface, wcagAaBodyText),
      ContrastPairing('agreed on surface', palette.agreedText, palette.surface, wcagAaBodyText),
      ContrastPairing('notice on surface', palette.noticeText, palette.surface, wcagAaBodyText),
      ContrastPairing(
          'error text on surface', palette.errorText, palette.surface, wcagAaBodyText),
      ContrastPairing('border on surface', palette.border, palette.surface, wcagAaLargeTextOrUi),
      ContrastPairing(
          'border on background', palette.border, palette.background, wcagAaLargeTextOrUi),
      // The chip's outline is what tells the two markers apart for a reader who
      // cannot separate the two fills, so it is the boundary that has to clear
      // the UI threshold, not the fill behind the words.
      ContrastPairing('default chip outline on surface', palette.defaultChipText,
          palette.surface, wcagAaLargeTextOrUi),
      ContrastPairing(
          'own chip outline on surface', palette.ownChipText, palette.surface, wcagAaLargeTextOrUi),
      // The code surface sits inside a card, so its own edge has to be visible
      // against the card behind it.
      ContrastPairing('code surface against the card', palette.border, palette.codeBackground,
          wcagAaLargeTextOrUi),
      // The rail is the one visual idea, and it is a non-text boundary drawn on
      // the card.
      ContrastPairing(
          'conflict rail on surface', palette.conflictText, palette.surface, wcagAaLargeTextOrUi),
      ContrastPairing(
          'agreed rail on surface', palette.agreedText, palette.surface, wcagAaLargeTextOrUi),
    ];

/// The WCAG 2.x contrast ratio between two opaque colours, from 1.0 to 21.0.
double contrastRatio(Color foreground, Color background) {
  final lighter = math.max(_relativeLuminance(foreground), _relativeLuminance(background));
  final darker = math.min(_relativeLuminance(foreground), _relativeLuminance(background));
  return (lighter + 0.05) / (darker + 0.05);
}

/// WCAG relative luminance of an opaque colour.
double _relativeLuminance(Color c) {
  final r = _channel(c.r);
  final g = _channel(c.g);
  final b = _channel(c.b);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/// One sRGB channel, already normalised to 0..1, linearised.
double _channel(double value) =>
    value <= 0.03928 ? value / 12.92 : math.pow((value + 0.055) / 1.055, 2.4).toDouble();

/// The text style for any counted figure: a line number, a row count.
///
/// Tabular figures, so a column of line numbers lines up and a number cannot be
/// misread because its digits are different widths.
const TextStyle figureStyle = TextStyle(
  fontFeatures: <FontFeature>[FontFeature.tabularFigures()],
  fontWeight: FontWeight.w600,
);

/// The text style for a declaration quoted out of a file. Monospace, so what
/// the reader sees on screen lines up character for character with what is in
/// the file they are about to open.
const TextStyle quotedLineStyle = TextStyle(
  fontFamily: 'monospace',
  fontFamilyFallback: <String>['Courier New', 'monospace'],
  fontSize: 13,
  height: 1.45,
);

/// Builds the Material theme from a palette.
ThemeData buildTheme(AppPalette palette) {
  final scheme = ColorScheme(
    brightness: palette.brightness,
    primary: palette.primary,
    onPrimary: palette.onPrimary,
    secondary: palette.primary,
    onSecondary: palette.onPrimary,
    error: palette.errorText,
    onError: palette.surface,
    surface: palette.surface,
    onSurface: palette.onSurface,
  );

  return ThemeData(
    useMaterial3: true,
    brightness: palette.brightness,
    colorScheme: scheme,
    scaffoldBackgroundColor: palette.background,
    dividerColor: palette.border,
    cardTheme: CardThemeData(
      color: palette.surface,
      elevation: 0,
      margin: const EdgeInsets.symmetric(vertical: 6),
      shape: RoundedRectangleBorder(
        side: BorderSide(color: palette.border),
        borderRadius: BorderRadius.circular(10),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      border: OutlineInputBorder(borderSide: BorderSide(color: palette.border)),
      enabledBorder: OutlineInputBorder(borderSide: BorderSide(color: palette.border)),
      labelStyle: TextStyle(color: palette.mutedText),
      helperStyle: TextStyle(color: palette.mutedText),
    ),
    appBarTheme: AppBarTheme(
      backgroundColor: palette.surface,
      foregroundColor: palette.onSurface,
      elevation: 0,
    ),
  );
}

/// Makes the palette reachable from any widget without passing it down by hand.
class AppTheme extends InheritedWidget {
  const AppTheme({required this.palette, required super.child, super.key});

  final AppPalette palette;

  static AppPalette of(BuildContext context) {
    final inherited = context.dependOnInheritedWidgetOfExactType<AppTheme>();
    if (inherited != null) {
      return inherited.palette;
    }
    return Theme.of(context).brightness == Brightness.dark ? darkPalette : lightPalette;
  }

  @override
  bool updateShouldNotify(AppTheme oldWidget) => oldWidget.palette != palette;
}
