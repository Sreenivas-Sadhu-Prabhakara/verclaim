package domain

import "testing"

// The version grammar is the arithmetic of this app, so it is table-driven and
// exact. Every case states the text as somebody really writes it and the set it
// resolves to, printed the way the report prints it.

func TestParseSpec_Resolves(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"a three-part version is one patch wide", "20.11.1", "20.11.1 up to 20.11.2"},
		{"a bare major is the whole major", "20", "20.0.0 up to 21.0.0"},
		{"a major and minor is the whole minor", "3.12", "3.12.0 up to 3.13.0"},
		{"an x wildcard ends the version", "1.25.x", "1.25.0 up to 1.26.0"},
		{"a star wildcard ends the version", "18.*", "18.0.0 up to 19.0.0"},
		{"a leading v is not part of the number", "v20.11.1", "20.11.1 up to 20.11.2"},
		{"go spells its toolchain with a prefix", "go1.25.13", "1.25.13 up to 1.25.14"},
		{"greater-or-equal is open above", ">=22", ">= 22.0.0"},
		{"strictly greater skips the whole block", ">1.2", ">= 1.3.0"},
		{"less-than is open below", "<4", "0.0.0 up to 4.0.0"},
		{"less-or-equal includes the block", "<=3.11", "0.0.0 up to 3.12.0"},
		{"a comma is an intersection", ">=3.9,<4", "3.9.0 up to 4.0.0"},
		{"a space is an intersection too", ">=18 <21", "18.0.0 up to 21.0.0"},
		{"an operator may be spaced off its version", ">= 3.9", ">= 3.9.0"},
		{"a double pipe is a union", "18 || 20 || >=22", "18.0.0 up to 19.0.0, or 20.0.0 up to 21.0.0, or >= 22.0.0"},
		{"a caret allows the rest of the major", "^20.1.0", "20.1.0 up to 21.0.0"},
		{"a caret on a zero major holds the minor", "^0.4.2", "0.4.2 up to 0.5.0"},
		{"a tilde allows the rest of the minor", "~3.11.2", "3.11.2 up to 3.12.0"},
		{"the compatible-release operator holds the part above", "~=3.11", "3.11.0 up to 4.0.0"},
		{"the compatible-release operator on three parts", "~=3.11.2", "3.11.2 up to 3.12.0"},
		{"an exclusion is subtracted", ">=3.9,!=3.10,<4", "3.9.0 up to 3.10.0, or 3.11.0 up to 4.0.0"},
		{"a bracketed list is a union, not an intersection", "[18, 20, 22]", "18.0.0 up to 19.0.0, or 20.0.0 up to 21.0.0, or 22.0.0 up to 23.0.0"},
		{"a quoted list entry keeps its own commas", "[\">=3.9,<4\", \"3.13\"]", "3.9.0 up to 4.0.0"},
		{"touching blocks merge into one interval", "[20, 21]", "20.0.0 up to 22.0.0"},
		{"a pre-release suffix is dropped and the release kept", "20.0.0-rc.1", "20.0.0 up to 20.0.1"},
		{"a star on its own is everything", "*", "any version"},
		{"quotes are not part of the value", "\"3.12\"", "3.12.0 up to 3.13.0"},
		{"a docker tag's suffix is not part of the version", "24-alpine", "24.0.0 up to 25.0.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec, err := ParseSpec(tc.text)
			if err != nil {
				t.Fatalf("ParseSpec(%q): %v", tc.text, err)
			}
			if got := spec.String(); got != tc.want {
				t.Errorf("ParseSpec(%q) = %s, want %s", tc.text, got, tc.want)
			}
		})
	}
}

// Nothing here is guessed. Every one of these is a real thing people write, and
// every one of them comes back as its own named reason.
func TestParseSpec_RefusesToGuess(t *testing.T) {
	cases := []struct {
		text string
		want UndecidedReason
	}{
		{"${{ matrix.node }}", ReasonExpression},
		{"${{ needs.build-info.outputs.default-python-version }}", ReasonExpression},
		{"${{ fromJSON(inputs.python-versions) }}", ReasonExpression},
		{"lts/*", ReasonFloatingTag},
		{"latest", ReasonFloatingTag},
		{"lts-alpine", ReasonFloatingTag},
		{"node", ReasonFloatingTag},
		{"stable", ReasonFloatingTag},
		{"${NODE_VERSION}", ReasonVariable},
		{"$GO_VERSION", ReasonVariable},
		{"sha256:2b1f4c9e", ReasonDigest},
		{"not a version at all", ReasonUnreadable},
		{"1.2.3.4", ReasonUnreadable},
		{"", ReasonUnreadable},
	}
	for _, tc := range cases {
		t.Run(tc.text, func(t *testing.T) {
			_, err := ParseSpec(tc.text)
			if err == nil {
				t.Fatalf("ParseSpec(%q) resolved to something; it must not guess", tc.text)
			}
			var parseErr ParseError
			if !asParseError(err, &parseErr) {
				t.Fatalf("ParseSpec(%q) returned %T, want a ParseError", tc.text, err)
			}
			if parseErr.Reason != tc.want {
				t.Errorf("ParseSpec(%q) reason = %q, want %q", tc.text, parseErr.Reason, tc.want)
			}
		})
	}
}

// A range that holds nothing is a real answer, not a parse failure. The two are
// told apart because one means "you wrote something unsatisfiable" and the
// other means "this app cannot read what you wrote".
func TestParseSpec_AnUnsatisfiableRangeIsNotAParseFailure(t *testing.T) {
	spec, err := ParseSpec(">=20 <19")
	if err != nil {
		t.Fatalf("ParseSpec: %v", err)
	}
	if !spec.IsEmpty() {
		t.Errorf("got %s, want the empty set", spec)
	}
}

func TestSpec_SetAlgebra(t *testing.T) {
	mustParse := func(text string) Spec {
		t.Helper()
		s, err := ParseSpec(text)
		if err != nil {
			t.Fatalf("ParseSpec(%q): %v", text, err)
		}
		return s
	}

	t.Run("intersection of disjoint sets is empty", func(t *testing.T) {
		if got := mustParse("20").Intersect(mustParse(">=22")); !got.IsEmpty() {
			t.Errorf("got %s, want nothing", got)
		}
	})
	t.Run("intersection of overlapping sets is the overlap", func(t *testing.T) {
		if got := mustParse(">=18").Intersect(mustParse("<21")).String(); got != "18.0.0 up to 21.0.0" {
			t.Errorf("got %s", got)
		}
	})
	t.Run("a set subtracted from itself is empty", func(t *testing.T) {
		if got := mustParse("20.11.1").Subtract(mustParse("20.11.1")); !got.IsEmpty() {
			t.Errorf("got %s, want nothing", got)
		}
	})
	t.Run("a point inside a range is a subset of it", func(t *testing.T) {
		if got := mustParse("22.3.1").Subtract(mustParse(">=22")); !got.IsEmpty() {
			t.Errorf("22.3.1 is inside >=22 but Subtract left %s", got)
		}
	})
	t.Run("a range is not a subset of a point inside it", func(t *testing.T) {
		if got := mustParse(">=22").Subtract(mustParse("22.3.1")); got.IsEmpty() {
			t.Errorf(">=22 is wider than 22.3.1 and Subtract left nothing")
		}
	})
	t.Run("two spellings of the same set compare equal", func(t *testing.T) {
		if !mustParse("20").Equal(mustParse(">=20 <21")) {
			t.Errorf("%s and %s hold the same versions and did not compare equal",
				mustParse("20"), mustParse(">=20 <21"))
		}
	})
	t.Run("10 sorts above 9, because the parts are whole numbers", func(t *testing.T) {
		a, b := Version{Major: 1, Minor: 10}, Version{Major: 1, Minor: 9}
		if !b.Less(a) {
			t.Errorf("1.9 did not sort below 1.10")
		}
	})
}
