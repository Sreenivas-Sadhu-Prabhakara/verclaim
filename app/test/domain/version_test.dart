import 'package:flutter_test/flutter_test.dart';
import 'package:verclaim_app/domain/version.dart';

/// The version grammar is the arithmetic of this app, so it is table-driven and
/// exact. The same table is asserted on the Go side; these are the same inputs
/// and the same expected strings.
void main() {
  group('it resolves what people actually write', () {
    const cases = <String, String>{
      '20.11.1': '20.11.1 up to 20.11.2',
      '20': '20.0.0 up to 21.0.0',
      '3.12': '3.12.0 up to 3.13.0',
      '1.25.x': '1.25.0 up to 1.26.0',
      'v20.11.1': '20.11.1 up to 20.11.2',
      'go1.25.13': '1.25.13 up to 1.25.14',
      '>=22': '>= 22.0.0',
      '>1.2': '>= 1.3.0',
      '<4': '0.0.0 up to 4.0.0',
      '<=3.11': '0.0.0 up to 3.12.0',
      '>=3.9,<4': '3.9.0 up to 4.0.0',
      '>=18 <21': '18.0.0 up to 21.0.0',
      '>= 3.9': '>= 3.9.0',
      '^20.1.0': '20.1.0 up to 21.0.0',
      '^0.4.2': '0.4.2 up to 0.5.0',
      '~3.11.2': '3.11.2 up to 3.12.0',
      '~=3.11': '3.11.0 up to 4.0.0',
      '~=3.11.2': '3.11.2 up to 3.12.0',
      '[18, 20, 22]':
          '18.0.0 up to 19.0.0, or 20.0.0 up to 21.0.0, or 22.0.0 up to 23.0.0',
      '[20, 21]': '20.0.0 up to 22.0.0',
      '20.0.0-rc.1': '20.0.0 up to 20.0.1',
      '*': 'any version',
      '"3.12"': '3.12.0 up to 3.13.0',
      '24-alpine': '24.0.0 up to 25.0.0',
      '18 || 20 || >=22':
          '18.0.0 up to 19.0.0, or 20.0.0 up to 21.0.0, or >= 22.0.0',
      '>=3.9,!=3.10,<4': '3.9.0 up to 3.10.0, or 3.11.0 up to 4.0.0',
    };
    cases.forEach((text, want) {
      test('$text resolves to $want', () {
        expect(parseSpec(text).toString(), want);
      });
    });
  });

  group('it refuses to guess', () {
    const cases = <String, String>{
      r'${{ matrix.node }}': 'ci-expression',
      'lts/*': 'floating-tag',
      'latest': 'floating-tag',
      'lts-alpine': 'floating-tag',
      'node': 'floating-tag',
      r'${NODE_VERSION}': 'variable',
      r'$GO_VERSION': 'variable',
      'sha256:2b1f4c9e': 'digest-pinned',
      'not a version at all': 'unreadable',
      '1.2.3.4': 'unreadable',
      '': 'unreadable',
    };
    cases.forEach((text, reason) {
      test('$text is undecided, for the reason $reason', () {
        expect(
          () => parseSpec(text),
          throwsA(isA<SpecParseException>()
              .having((e) => e.reason, 'reason', reason)),
        );
      });
    });
  });

  // Python is not npm. The same table is asserted on the Go side, and every
  // expectation in it was checked against the reference implementation -- pip's
  // own packaging library, SpecifierSet(spec).contains(version).
  group('PEP 440 is not npm', () {
    const pep440 = <String, String>{
      '>3.9': '>= 3.9.1',
      '<=3.12': '0.0.0 up to 3.12.1',
      '>=3.9': '>= 3.9.0',
      '<3.12': '0.0.0 up to 3.12.0',
      '==3.9': '3.9.0 up to 3.9.1',
      '==3.9.*': '3.9.0 up to 3.10.0',
      '~=3.11': '3.11.0 up to 4.0.0',
      '>=3.9,<4': '3.9.0 up to 4.0.0',
      '>=3.9,<=3.12': '3.9.0 up to 3.12.1',
      '>=3.9,!=3.10,<3.12': '3.9.0 up to 3.10.0, or 3.10.1 up to 3.12.0',
    };
    const block = <String, String>{
      '>3.9': '>= 3.10.0',
      '<=3.12': '0.0.0 up to 3.13.0',
      '>=3.9': '>= 3.9.0',
      '<3.12': '0.0.0 up to 3.12.0',
      '==3.9': '3.9.0 up to 3.10.0',
      '==3.9.*': '3.9.0 up to 3.10.0',
      '~=3.11': '3.11.0 up to 4.0.0',
      '>=3.9,<4': '3.9.0 up to 4.0.0',
      '>=3.9,<=3.12': '3.9.0 up to 3.13.0',
      '>=3.9,!=3.10,<3.12': '3.9.0 up to 3.10.0, or 3.11.0 up to 3.12.0',
    };
    pep440.forEach((text, want) {
      test('$text reads as $want under PEP 440', () {
        expect(parseSpec(text, grammarPep440).toString(), want);
        // And the block grammar is asserted too, so a change that quietly
        // merges the two fails here rather than in a user's repository.
        expect(parseSpec(text, grammarBlock).toString(), block[text]);
      });
    });

    test('PEP 440 defines no bare version and no npm operators', () {
      for (final text in <String>['3.9', '^3.9', '~3.9']) {
        expect(
          () => parseSpec(text, grammarPep440),
          throwsA(isA<SpecParseException>()),
          reason: 'PEP 440 does not define $text',
        );
      }
    });
  });

  test('an unsatisfiable range is a real answer, not a parse failure', () {
    expect(parseSpec('>=20 <19').isEmpty, isTrue);
  });

  group('the set algebra', () {
    test('disjoint sets intersect to nothing', () {
      expect(parseSpec('20').intersect(parseSpec('>=22')).isEmpty, isTrue);
    });
    test('overlapping sets intersect to the overlap', () {
      expect(parseSpec('>=18').intersect(parseSpec('<21')).toString(),
          '18.0.0 up to 21.0.0');
    });
    test('a point inside a range is a subset of it', () {
      expect(parseSpec('22.3.1').subtract(parseSpec('>=22')).isEmpty, isTrue);
    });
    test('a range is not a subset of a point inside it', () {
      expect(parseSpec('>=22').subtract(parseSpec('22.3.1')).isEmpty, isFalse);
    });
    test('two spellings of the same set compare equal', () {
      expect(parseSpec('20').equals(parseSpec('>=20 <21')), isTrue);
    });
    test('10 sorts above 9, because the parts are whole numbers', () {
      expect(const Version(1, 9) < const Version(1, 10), isTrue);
    });
  });
}
