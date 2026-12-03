package utils

import "testing"

func TestTrimStrings(t *testing.T) {
	s1 := "  \u3000abc\u3000\t\n "
	s2 := "\u3000テスト 部品\u3000"
	TrimStrings(&s1, &s2, nil)

	if s1 != "abc" {
		t.Fatalf("expected 'abc', got %q", s1)
	}
	if s2 != "テスト 部品" {
		t.Fatalf("expected 'テスト 部品', got %q", s2)
	}
}

func TestParseFlexibleDate_RejectsZeroDates(t *testing.T) {
	for _, invalid := range []string{"0000-00-00", "0000-01-01", "0000/01/01"} {
		if _, err := ParseFlexibleDate(invalid); err == nil {
			t.Fatalf("expected error for %q, got nil", invalid)
		}
	}
}
