package search

import (
	"testing"
)

func TestParseFindBareAndFilterOnly(t *testing.T) {
	q, operands, err := ParseFindArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(operands) != 0 || len(q.PositiveTags) != 0 {
		t.Fatalf("bare find query=%#v operands=%v", q, operands)
	}
	q, _, err = ParseFindArgs([]string{"--untagged", "--type", "file"})
	if err != nil {
		t.Fatal(err)
	}
	if !q.Untagged || q.ObjectType != "file" {
		t.Fatalf("filter-only query=%#v", q)
	}
}

func TestParseFindPositiveExcludeAndHistory(t *testing.T) {
	q, _, err := ParseFindArgs([]string{"--any", "--exclude", "work,business", "--ignore-case", "holiday,location:Italy"})
	if err != nil {
		t.Fatal(err)
	}
	if !q.AnyMatch || !q.IgnoreCase || len(q.PositiveTags) != 2 || len(q.ExcludedTags) != 2 {
		t.Fatalf("query=%#v", q)
	}
}

func TestParseFindRejectsConflictsAndInvalidType(t *testing.T) {
	for _, args := range [][]string{
		{"--include-deleted", "--deleted"},
		{"--untagged", "holiday"},
		{"--any"},
		{"--type", "pipe"},
		{"--include-deleted", "--deleted", "holiday"},
		{"holiday", "--any"},
	} {
		if _, _, err := ParseFindArgs(args); err == nil {
			t.Fatalf("invalid find arguments accepted: %v", args)
		}
	}
}

func TestParseFindRejectsRepeatedOptions(t *testing.T) {
	if _, _, err := ParseFindArgs([]string{"--name", "*.jpg", "--name", "*.png"}); err == nil {
		t.Fatal("repeated --name accepted")
	}
	if _, _, err := ParseFindArgs([]string{"-i", "-i", "holiday"}); err == nil {
		t.Fatal("repeated -i accepted")
	}
}

func TestParseFindScopeLiteralAndTerminator(t *testing.T) {
	q, _, err := ParseFindArgs([]string{"--scope", "photos", "--name", "*.jpg", "holiday"})
	if err != nil {
		t.Fatal(err)
	}
	if q.Scope != "photos" || q.NamePattern != "*.jpg" {
		t.Fatalf("query=%#v", q)
	}
	q, operands, err := ParseFindArgs([]string{"--", "--holiday"})
	if err != nil {
		t.Fatal(err)
	}
	if len(operands) != 1 || operands[0] != "--holiday" {
		t.Fatalf("terminator query=%#v operands=%v", q, operands)
	}
}
