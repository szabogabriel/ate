package tag

import (
	"testing"
	"unicode/utf8"
)

func TestParsePlainAndCategorizedTags(t *testing.T) {
	tags, err := ParseList(" holiday , location: Italy ,2026 ")
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 3 {
		t.Fatalf("tag count=%d, want 3", len(tags))
	}
	if tags[0].Category != "" || tags[0].Value != "holiday" {
		t.Fatalf("plain tag=%#v", tags[0])
	}
	if tags[1].Category != "location" || tags[1].Value != "Italy" {
		t.Fatalf("categorized tag=%#v", tags[1])
	}
	if tags[2].String() != "2026" {
		t.Fatalf("tag=%q", tags[2].String())
	}
}

func TestParseDeduplicatesExactIdentity(t *testing.T) {
	tags, err := ParseList("Italy,Italy,location:Italy,location:Italy")
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Fatalf("deduplicated tags=%#v", tags)
	}
}

func TestParsePreservesCaseAndUnicode(t *testing.T) {
	tags, err := ParseList("Italy,italy,location:日本")
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 3 {
		t.Fatalf("tags=%#v", tags)
	}
	if !utf8.ValidString(tags[2].Value) {
		t.Fatal("Unicode value was modified")
	}
}

func TestParseRejectsInvalidForms(t *testing.T) {
	for _, expression := range []string{
		"",
		"holiday,,2026",
		":Italy",
		"location:",
		"location:Italy:extra",
	} {
		if _, err := ParseList(expression); err == nil {
			t.Fatalf("invalid expression accepted: %q", expression)
		}
	}
}

func TestParseWhitespaceAndInternalSpaces(t *testing.T) {
	tags, err := ParseList("  location :  Italy 2026  , Summer Vacation ")
	if err != nil {
		t.Fatal(err)
	}
	if tags[0].Category != "location" || tags[0].Value != "Italy 2026" {
		t.Fatalf("tag=%#v", tags[0])
	}
	if tags[1].Value != "Summer Vacation" {
		t.Fatalf("tag=%#v", tags[1])
	}
}
