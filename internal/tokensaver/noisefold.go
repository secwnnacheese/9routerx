// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package tokensaver

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// NoiseFold is the substance-preserving replacement for RTK payload
// compression. RTK's include-pattern filters delete lines the model may
// need (the 1 Jan 2027 A/B shadow measured 49% quartile-needle survival
// for the default configuration), so RTK stays behind its opt-in guard.
// NoiseFold only folds boilerplate whose information survives the fold:
//
//   - ANSI escape sequences and carriage-return progress overwrites (the
//     terminal's final state is what the agent would have read),
//   - trailing whitespace, runs of blank lines, and consecutive duplicate
//     lines folded with their count,
//   - verbose test PASS boilerplate folded into a name list (FAIL, SKIP
//     and panic lines stay verbatim; a slow PASS keeps its duration line),
//   - a common path prefix factored into one header line (find/grep),
//   - constant owner/group columns in `ls -l` factored into one header.
//
// Nothing is truncated and no line's substance is dropped: every test
// name, path, count and diagnostic line is still present, so the fold is
// a zero-impact saving rather than a quality trade. The same gates as RTK
// apply: the originating command must resolve to a single non-read-like
// command, structured JSON is never rewritten, protected tools and error
// results never reach here (the message walker skips them), and the
// result is never larger than the input.
func NoiseFoldText(text string, command string) string {
	if len(text) <= MinCompressSize {
		return text
	}
	resolved, ok := resolveCommand(command)
	if !ok || isStructuredOutput(strings.TrimSpace(text)) {
		return text
	}
	out := foldNoise(text, resolved)
	if len(out) >= len(text) {
		return text
	}
	return out
}

// NoiseFoldMessages folds tool-result content in a request body, sharing
// the RTK message walker (protected tools, error results and the size
// floor are handled there).
func NoiseFoldMessages(body []byte) ([]byte, bool) {
	return compressMessagesWith(body, NoiseFoldText)
}

var (
	reANSI = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]|\x1b\\][^\x07\x1b]*(\x07|\x1b\\\\)|\x1b[@-Z\\\\-_]")
	// go test -v result lines; subtests are indented.
	reGoPass = regexp.MustCompile(`^\s*--- PASS: (\S+) \(([\d.]+)s\)$`)
	reGoRun  = regexp.MustCompile(`^=== (?:RUN|PAUSE|CONT)\s+(\S+)$`)
	// pytest -v result lines.
	rePytestPass = regexp.MustCompile(`^(\S+::\S+)\s+PASSED\s*(?:\[\s*\d+%\])?$`)
	// ls -l entry lines.
	reLsEntry = regexp.MustCompile(`^([dlbcps-][rwxstST-]{9}[.+@]?)\s+(\d+)\s+(\S+)\s+(\S+)\s+(.*)$`)
)

func foldNoise(text string, resolved string) string {
	// A diff is substance line by line: blank context lines and repeated
	// braces are part of the hunk its header counts. Only terminal noise
	// (ANSI, progress overwrites) may be folded there.
	isDiff := strings.HasPrefix(resolved, "git diff") ||
		strings.HasPrefix(resolved, "git show") ||
		strings.Contains(resolved, " log -p") ||
		strings.Contains(resolved, " log --patch")

	lines := strings.Split(reANSI.ReplaceAllString(text, ""), "\n")
	for i, ln := range lines {
		if strings.Contains(ln, "\r") {
			ln = strings.TrimSuffix(ln, "\r")
			if idx := strings.LastIndex(ln, "\r"); idx >= 0 {
				ln = ln[idx+1:]
			}
		}
		if !isDiff {
			ln = strings.TrimRight(ln, " \t")
		}
		lines[i] = ln
	}
	if isDiff {
		return strings.Join(lines, "\n")
	}

	first := strings.Fields(resolved)[0]
	switch {
	case first == "go" && strings.Contains(resolved, "go test"):
		lines = foldGoTestPass(lines)
	case first == "pytest" || strings.Contains(resolved, "-m pytest"):
		lines = foldPytestPass(lines)
	case first == "ls":
		lines = foldLsOwnerGroup(lines)
	case first == "find" || first == "grep" || first == "rg":
		lines = factorPathPrefix(lines)
	}
	lines = collapseBlankLines(lines)
	lines = foldConsecutiveDuplicates(lines)
	return strings.Join(lines, "\n")
}

// foldGoTestPass folds `=== RUN` / `--- PASS` boilerplate into one
// `PASS n: name, name` line per run of passes. A RUN line is dropped only
// when its test has a PASS line later; a test that hung or panicked keeps
// its RUN line and everything after it verbatim. Slow passes (>= 1s) keep
// their duration line. FAIL/SKIP/output lines flush the pending names and
// pass through untouched.
func foldGoTestPass(lines []string) []string {
	passed := map[string]bool{}
	for _, ln := range lines {
		if m := reGoPass.FindStringSubmatch(ln); m != nil {
			passed[m[1]] = true
		}
	}
	out := make([]string, 0, len(lines))
	var names []string
	flush := func() {
		if len(names) > 0 {
			out = append(out, fmt.Sprintf("PASS %d: %s", len(names), strings.Join(names, ", ")))
			names = names[:0]
		}
	}
	for _, ln := range lines {
		if m := reGoPass.FindStringSubmatch(ln); m != nil {
			if secs, err := strconv.ParseFloat(m[2], 64); err == nil && secs >= 1.0 {
				flush()
				out = append(out, ln)
			} else {
				names = append(names, m[1])
			}
			continue
		}
		if m := reGoRun.FindStringSubmatch(ln); m != nil && passed[m[1]] {
			continue
		}
		flush()
		out = append(out, ln)
	}
	flush()
	return out
}

// foldPytestPass folds `path::test PASSED [ nn%]` lines into one
// `PASSED n: path::test, ...` line per run. FAILED/SKIPPED/ERROR lines
// and the summary pass through verbatim.
func foldPytestPass(lines []string) []string {
	out := make([]string, 0, len(lines))
	var names []string
	flush := func() {
		if len(names) > 0 {
			out = append(out, fmt.Sprintf("PASSED %d: %s", len(names), strings.Join(names, ", ")))
			names = names[:0]
		}
	}
	for _, ln := range lines {
		if m := rePytestPass.FindStringSubmatch(strings.TrimSpace(ln)); m != nil {
			names = append(names, m[1])
			continue
		}
		flush()
		out = append(out, ln)
	}
	flush()
	return out
}

// foldLsOwnerGroup drops the owner/group columns of `ls -l` when one pair
// covers at least 90% of at least 20 entries, stating the pair and its
// coverage in a header line. Entries with a different owner keep their
// full line, so no ownership fact is lost.
func foldLsOwnerGroup(lines []string) []string {
	if len(lines) > 0 && strings.HasPrefix(lines[0], "... (owner/group columns omitted") {
		return lines // already folded; folding again would misread columns
	}
	counts := map[[2]string]int{}
	total := 0
	for _, ln := range lines {
		if m := reLsEntry.FindStringSubmatch(ln); m != nil {
			counts[[2]string{m[3], m[4]}]++
			total++
		}
	}
	var pair [2]string
	best := 0
	for p, n := range counts {
		if n > best {
			pair, best = p, n
		}
	}
	if best < 20 || float64(best)/float64(total) < 0.9 {
		return lines
	}
	out := make([]string, 0, len(lines)+1)
	out = append(out, fmt.Sprintf("... (owner/group columns omitted; %d/%d entries are %s:%s)", best, total, pair[0], pair[1]))
	for _, ln := range lines {
		if m := reLsEntry.FindStringSubmatch(ln); m != nil && m[3] == pair[0] && m[4] == pair[1] {
			out = append(out, m[1]+" "+m[2]+" "+m[5])
			continue
		}
		out = append(out, ln)
	}
	return out
}

// factorPathPrefix replaces a directory prefix shared by at least 90% of
// at least 20 lines with one header line naming it. Every path remains
// exactly reconstructible; lines without the prefix pass through.
func factorPathPrefix(lines []string) []string {
	var cand []string
	for _, ln := range lines {
		if strings.TrimSpace(ln) != "" {
			cand = append(cand, ln)
		}
	}
	if len(cand) < 20 {
		return lines
	}
	prefix := cand[0]
	for _, ln := range cand[1:] {
		i := 0
		for i < len(prefix) && i < len(ln) && prefix[i] == ln[i] {
			i++
		}
		prefix = prefix[:i]
		if prefix == "" {
			return lines
		}
	}
	idx := strings.LastIndex(prefix, "/")
	if idx < 0 {
		return lines
	}
	prefix = prefix[:idx+1]
	if len(prefix) < 8 {
		return lines
	}
	cover := 0
	for _, ln := range cand {
		if strings.HasPrefix(ln, prefix) {
			cover++
		}
	}
	if float64(cover)/float64(len(cand)) < 0.9 {
		return lines
	}
	out := make([]string, 0, len(lines)+1)
	out = append(out, fmt.Sprintf("... (paths below omit the common prefix %s)", prefix))
	for _, ln := range lines {
		out = append(out, strings.TrimPrefix(ln, prefix))
	}
	return out
}

func collapseBlankLines(lines []string) []string {
	out := lines[:0]
	blank := false
	for _, ln := range lines {
		if ln == "" {
			if blank {
				continue
			}
			blank = true
		} else {
			blank = false
		}
		out = append(out, ln)
	}
	return out
}

// foldConsecutiveDuplicates folds a run of 3+ identical non-blank lines
// into the line plus a count marker. Runs of 2 stay verbatim: the marker
// would cost more than it saves.
func foldConsecutiveDuplicates(lines []string) []string {
	out := make([]string, 0, len(lines))
	for i := 0; i < len(lines); {
		j := i
		for j+1 < len(lines) && lines[j+1] == lines[i] && lines[i] != "" {
			j++
		}
		out = append(out, lines[i])
		if n := j - i + 1; n >= 3 {
			out = append(out, fmt.Sprintf("... (previous line repeated %d more times)", n-1))
		} else if n == 2 {
			out = append(out, lines[i])
		}
		i = j + 1
	}
	return out
}
