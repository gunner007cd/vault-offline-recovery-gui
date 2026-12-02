package main

import (
	"os"
	"strings"
	"testing"
)

// A read-only Win32 EDIT sends WM_CTLCOLORSTATIC instead of WM_CTLCOLOREDIT.
// Its background must remain opaque while the user scrolls the summary;
// transparent text painting leaves stale glyphs on the previous lines.
func TestReadOnlyRecoverySummaryUsesOpaqueEditBackground(t *testing.T) {
	body, err := os.ReadFile("summary_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	source := string(body)
	for _, required := range []string{
		"case wmCtlColorEdit, wmCtlColorStatic:",
		"if lp == summaryWin.text {",
		"procSetTextColor.Call(wp, shadeText)",
		"procSetBkMode.Call(wp, 2) // OPAQUE",
		"procSetBkColor.Call(wp, shadeInput)",
		"return brushInput",
	} {
		if !strings.Contains(source, required) {
			t.Errorf("summary edit must repaint on an opaque background; missing %q", required)
		}
	}
}
