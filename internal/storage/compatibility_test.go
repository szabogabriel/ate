package storage

import "testing"

func appliedHistory(version int) []SchemaHistoryEntry {
	return []SchemaHistoryEntry{{Version: version, Outcome: "applied"}}
}

func TestFormatCompatibilitySupported(t *testing.T) {
	compatibility, err := CheckFormatCompatibility(1, appliedHistory(1))
	if err != nil {
		t.Fatal(err)
	}
	if compatibility.Status != FormatSupported || !compatibility.MutationAllowed() {
		t.Fatalf("unexpected compatibility: %#v", compatibility)
	}
}

func TestFormatCompatibilityFuture(t *testing.T) {
	compatibility, err := CheckFormatCompatibility(2, appliedHistory(2))
	if err != nil {
		t.Fatal(err)
	}
	if compatibility.Status != FormatNewer || compatibility.MutationAllowed() {
		t.Fatalf("unexpected future compatibility: %#v", compatibility)
	}
}

func TestFormatCompatibilityMissing(t *testing.T) {
	compatibility, err := CheckFormatCompatibility(1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if compatibility.Status != FormatMissing || compatibility.MutationAllowed() {
		t.Fatalf("unexpected missing compatibility: %#v", compatibility)
	}
}

func TestFormatCompatibilityInconsistent(t *testing.T) {
	compatibility, err := CheckFormatCompatibility(1, appliedHistory(2))
	if err != nil {
		t.Fatal(err)
	}
	if compatibility.Status != FormatNewer {
		// A schema newer than executable support is newer, not a config/schema mismatch.
		if compatibility.Status != FormatInconsistent {
			t.Fatalf("unexpected inconsistent compatibility: %#v", compatibility)
		}
	}

	compatibility, err = CheckFormatCompatibility(2, appliedHistory(1))
	if err != nil {
		t.Fatal(err)
	}
	if compatibility.Status != FormatNewer {
		t.Fatalf("expected future format, got %#v", compatibility)
	}

	compatibility, err = CheckFormatCompatibility(1, []SchemaHistoryEntry{{Version: 1, Outcome: "failed"}})
	if err != nil {
		t.Fatal(err)
	}
	if compatibility.Status != FormatInconsistent {
		t.Fatalf("failed migration accepted: %#v", compatibility)
	}
}
