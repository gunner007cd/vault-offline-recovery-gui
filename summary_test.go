package main

import (
	"strings"
	"testing"
)

func TestRecoverySummaryDistinguishesVerifiedPartialRestore(t *testing.T) {
	r := Report{Point: "point", Items: []ItemReport{{Item: "Flash Drive", Type: "folder", Files: 12, Bytes: 640, Pruned: 2}}}
	clean := recoverySummaryText(r)
	if !strings.Contains(clean, "RECOVERY CONFIRMED") || strings.Contains(clean, "VERIFIED PARTIAL RESTORE") {
		t.Fatalf("unexpected clean summary: %q", clean)
	}
	if recoverySummaryTitle(r) != "Vault Recovery — Confirmed Summary" {
		t.Fatal("normal restore title incorrect")
	}
	r.Items[0].Skipped = make([]struct {
		Path   string `json:"path"`
		Reason string `json:"reason"`
	}, 1)
	r.Items[0].Skipped[0].Path = "skipped/file.txt"
	r.Items[0].Skipped[0].Reason = "already exists"
	partial := recoverySummaryText(r)
	for _, text := range []string{"VERIFIED PARTIAL RESTORE", "WARNING:", "SKIPPED BY VAULT", "skipped/file.txt", "already exists"} {
		if !strings.Contains(partial, text) {
			t.Fatalf("partial summary missing %q", text)
		}
	}
	if strings.Contains(partial, "RECOVERY CONFIRMED BY ORIGINAL VAULT EXECUTABLE") {
		t.Fatal("partial restore must not have clean-success banner")
	}
	if recoverySummaryTitle(r) != "Vault Recovery — Verified Partial Restore" {
		t.Fatal("partial restore title incorrect")
	}
}
