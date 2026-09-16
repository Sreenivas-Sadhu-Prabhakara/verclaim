import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:verclaim_app/theme.dart';

/// The contrast gate.
///
/// Nothing in this app writes a contrast ratio down. Each pairing the theme
/// actually renders is computed here, printed, and asserted against its WCAG
/// threshold, in light and in dark. A hand-authored ratio in a README is a
/// claim; this is the only place the app is allowed to make one.
void main() {
  for (final entry in <String, AppPalette>{
    'light': lightPalette,
    'dark': darkPalette,
  }.entries) {
    group('${entry.key} palette', () {
      for (final pairing in contrastPairings(entry.value)) {
        test('${pairing.name} clears its threshold', () {
          final ratio = contrastRatio(pairing.foreground, pairing.background);
          // Printed so the gate shows its working rather than only its verdict.
          debugPrint('${entry.key} · ${pairing.name}: '
              '${ratio.toStringAsFixed(2)} against a minimum of '
              '${pairing.minimumRatio.toStringAsFixed(1)}');
          expect(ratio, greaterThanOrEqualTo(pairing.minimumRatio),
              reason: '${entry.key} ${pairing.name} computes '
                  '${ratio.toStringAsFixed(2)}');
        });
      }
    });
  }

  test('the two palettes define the same roles', () {
    expect(contrastPairings(lightPalette).map((p) => p.name),
        contrastPairings(darkPalette).map((p) => p.name));
  });

  group('the ratio itself is computed correctly', () {
    test('black on white is the maximum', () {
      expect(contrastRatio(const Color(0xFF000000), const Color(0xFFFFFFFF)),
          closeTo(21.0, 0.01));
    });

    test('a colour against itself is the minimum', () {
      expect(contrastRatio(const Color(0xFF0B5C55), const Color(0xFF0B5C55)),
          closeTo(1.0, 0.0001));
    });

    test('the order of the two colours does not matter', () {
      const a = Color(0xFF0B5C55);
      const b = Color(0xFFF2F5F4);
      expect(contrastRatio(a, b), closeTo(contrastRatio(b, a), 0.0001));
    });
  });
}
