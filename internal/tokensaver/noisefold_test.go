// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package tokensaver

import (
	"fmt"
	"strings"
	"testing"
)

// pad makes a payload clear the MinCompressSize floor without adding
// foldable noise of its own.
func pad(s string) string {
	for len(s) <= MinCompressSize {
		s += "\nfiller line with distinct content " + fmt.Sprint(len(s))
	}
	return s
}

func TestNoiseFoldGatesIdentity(t *testing.T) {
	doc := pad("# Report\n\n" + strings.Repeat("ERROR mentioned in prose, not a log line.\n", 30))
	jsonDoc := pad("{\n" + strings.Repeat(`  "key": "value",`+"\n", 40) + `  "last": 1` + "\n}")
	tests := []struct {
		name    string
		text    string
		command string
	}{
		{"empty command", doc, ""},
		{"read-like cat", doc, "cat report.md"},
		{"compound", doc, "df -h; du -sh ."},
		{"rtk cli already compressed", doc, "rtk git status"},
		{"structured json", jsonDoc, "curl -s localhost:20128/api/usage"},
		{"below size floor", "=== RUN TestA\n--- PASS: TestA (0.00s)\n", "go test ./... -v"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NoiseFoldText(tt.text, tt.command); got != tt.text {
				t.Errorf("NoiseFoldText rewrote a gated body:\n%s", got)
			}
		})
	}
}

func TestNoiseFoldGoTestPass(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "=== RUN   TestCase%d\n--- PASS: TestCase%d (0.00s)\n", i, i)
	}
	b.WriteString("=== RUN   TestSlow\n--- PASS: TestSlow (2.50s)\n")
	b.WriteString("=== RUN   TestBroken\n    broken_test.go:12: needle failure detail\n--- FAIL: TestBroken (0.01s)\n")
	b.WriteString("=== RUN   TestSkipped\n--- SKIP: TestSkipped (0.00s)\n")
	b.WriteString("=== RUN   TestHung\n")
	b.WriteString("FAIL\tpkg/example\t0.123s\n")
	in := b.String()
	got := NoiseFoldText(in, "go test ./... -v")
	if len(got) >= len(in) {
		t.Fatalf("expected saving, got %d >= %d bytes", len(got), len(in))
	}
	for _, want := range []string{
		"PASS 30: TestCase0", "TestCase29",
		"--- PASS: TestSlow (2.50s)",
		"--- FAIL: TestBroken (0.01s)", "needle failure detail",
		"--- SKIP: TestSkipped (0.00s)",
		"=== RUN   TestHung",
		"FAIL\tpkg/example\t0.123s",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("folded output lost %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "=== RUN   TestCase0") {
		t.Errorf("RUN boilerplate for a passed test survived:\n%s", got)
	}
	if again := NoiseFoldText(got, "go test ./... -v"); again != got {
		t.Errorf("fold is not idempotent:\nfirst:\n%s\nsecond:\n%s", got, again)
	}
}

func TestNoiseFoldPytestPass(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "tests/test_mod.py::test_case_%d PASSED [%3d%%]\n", i, i*3)
	}
	b.WriteString("tests/test_mod.py::test_broken FAILED [100%]\n")
	b.WriteString("tests/test_mod.py::test_skip SKIPPED [100%]\n")
	b.WriteString("1 failed, 30 passed, 1 skipped in 0.42s\n")
	got := NoiseFoldText(b.String(), "pytest -v")
	for _, want := range []string{
		"PASSED 30: tests/test_mod.py::test_case_0", "test_case_29",
		"tests/test_mod.py::test_broken FAILED [100%]",
		"tests/test_mod.py::test_skip SKIPPED [100%]",
		"1 failed, 30 passed, 1 skipped in 0.42s",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("folded output lost %q:\n%s", want, got)
		}
	}
}

func TestNoiseFoldPathPrefix(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "internal/tokensaver/file_%02d.go\n", i)
	}
	got := NoiseFoldText(b.String(), "find internal -name '*.go' | sort")
	if !strings.Contains(got, "... (paths below omit the common prefix internal/tokensaver/)") {
		t.Fatalf("prefix header missing:\n%s", got)
	}
	if !strings.Contains(got, "\nfile_39.go") || strings.Contains(got, "internal/tokensaver/file_") {
		t.Errorf("paths not factored:\n%s", got)
	}
	if again := NoiseFoldText(got, "find internal -name '*.go' | sort"); again != got {
		t.Errorf("fold is not idempotent:\n%s\n---\n%s", got, again)
	}
}

func TestNoiseFoldLsOwnerGroup(t *testing.T) {
	var b strings.Builder
	b.WriteString("internal/handlers:\ntotal 468\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "-rw-rw---- 1 root nogroup %6d Dec 31 14:08 file_%02d.go\n", 1000+i, i)
	}
	b.WriteString("-rwxr-x--- 1 alice devs 4096 Jan  1 09:00 special.sh\n")
	got := NoiseFoldText(b.String(), "ls -laR internal/handlers")
	for _, want := range []string{
		"... (owner/group columns omitted; 30/31 entries are root:nogroup)",
		"-rw-rw---- 1 1000 Dec 31 14:08 file_00.go",
		"-rwxr-x--- 1 alice devs 4096 Jan  1 09:00 special.sh",
		"total 468",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("folded output lost %q:\n%s", want, got)
		}
	}
	if again := NoiseFoldText(got, "ls -laR internal/handlers"); again != got {
		t.Errorf("fold is not idempotent:\n%s\n---\n%s", got, again)
	}
}

func TestNoiseFoldTerminalNoiseAndDuplicates(t *testing.T) {
	var b strings.Builder
	b.WriteString("\x1b[31mERROR\x1b[0m needle line   \n")
	for i := 0; i < 50; i++ {
		b.WriteString("downloading package chunk\n")
	}
	b.WriteString("progress 10%\rprogress 55%\rprogress 100%\n")
	b.WriteString("\n\n\n\nfinal line\n")
	got := NoiseFoldText(b.String(), "npm install")
	for _, want := range []string{
		"ERROR needle line\n",
		"downloading package chunk\n... (previous line repeated 49 more times)",
		"progress 100%",
		"final line",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("folded output lost %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\x1b[") || strings.Contains(got, "progress 55%") {
		t.Errorf("terminal noise survived:\n%q", got)
	}
}

func TestNoiseFoldDiffUntouched(t *testing.T) {
	var b strings.Builder
	b.WriteString("diff --git a/x.go b/x.go\n@@ -1,40 +1,40 @@\n")
	for i := 0; i < 40; i++ {
		b.WriteString(" }\n")
	}
	b.WriteString("+\n+\n+\n")
	in := b.String()
	if got := NoiseFoldText(in, "git diff HEAD~1"); got != in {
		t.Errorf("diff body was rewritten:\n%s", got)
	}
}

func TestNoiseFoldNeverGrows(t *testing.T) {
	// Distinct lines, nothing foldable: identity, never a marker tax.
	var b strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "unique log line number %d with some text\n", i)
	}
	in := b.String()
	if got := NoiseFoldText(in, "journalctl -u gateway -n 40"); got != in {
		t.Errorf("unfoldable body changed:\n%s", got)
	}
}
