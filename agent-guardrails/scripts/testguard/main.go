// Command testguard fails a change that makes the tests or the gate weaker
// than they are at the merge base. An implementer that cannot make a test
// pass can delete it, skip it, drop its assertions, lower the coverage floor
// or edit the expected output; each of those turns the gate green. This
// program compares the working tree with the merge base and reports:
//
//   - deleted-test-file: a test file removed, with tests that reappear nowhere;
//   - removed-test: a named test gone from a file and not added elsewhere;
//   - new-skip: more skip, expected-failure or focus markers than at the base;
//   - fewer-assertions: fewer assertions in a file, when the change as a
//     whole also has fewer;
//   - lowered-floor, raised-ceiling: a number in a listed threshold file
//     moved the weaker way, or its key went away;
//   - protected-path: any change to a path the configuration protects.
//
// The configuration (testguard.conf) is read from the merge base, not from
// the working tree, so a change cannot loosen the check that judges it; the
// configuration and this program's own directory are always protected. A
// finding is approved only by its key in -approved or TESTGUARD_APPROVED,
// which CI fills from something only a person can set. There is no in-file
// opt-out: whoever weakened the test could write that too.
//
// What it cannot see: an assertion replaced by a weaker one, a table row
// removed, an expected value changed to match wrong output, padding
// assertions added to hide a removal. Counts are a tripwire; mutation
// testing and review are the controls for test strength.
//
// Copy this directory into scripts/testguard/ in a repository and run it
// from the gate: `go run ./scripts/testguard`. It uses only the standard
// library and git. Exit status: 0 clean, 1 unapproved findings, 2 when the
// comparison could not be made (which fails the gate rather than passing it).
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const selfDir = "scripts/testguard/**"

// lang holds the patterns that recognise tests, assertions and skips in one
// family of languages. A project adds assertion patterns with `assert`.
type lang struct {
	name    string
	comment *regexp.Regexp // whole-line comments, dropped before counting
	block   *regexp.Regexp // block comments, dropped before counting
	tests   *regexp.Regexp // the first non-empty group is the test's name
	asserts *regexp.Regexp
	skips   *regexp.Regexp
}

var (
	goLang = &lang{
		name:    "go",
		comment: regexp.MustCompile(`(?m)^[ \t]*//.*$`),
		block:   regexp.MustCompile(`(?s)/\*.*?\*/`),
		tests:   regexp.MustCompile(`(?m)^func\s+(?:\([^)]*\)\s*)?((?:Test|Fuzz|Example)\w*)\s*\(`),
		asserts: regexp.MustCompile(`\b(?:t|b|f|tb)\.(?:Error|Errorf|Fatal|Fatalf|Fail|FailNow)\(|\b(?:assert|require)\.\w+\(|(?m)^[ \t]*//[ \t]*(?:Unordered output|Output):`),
		skips:   regexp.MustCompile(`\.Skip(?:f|Now)?\(`),
	}
	pyLang = &lang{
		name:    "python",
		comment: regexp.MustCompile(`(?m)^[ \t]*#.*$`),
		tests:   regexp.MustCompile(`(?m)^[ \t]*(?:async[ \t]+)?def[ \t]+(test\w*)[ \t]*\(`),
		asserts: regexp.MustCompile(`(?m)^[ \t]*assert\b|\bself\.assert\w+\(|\bpytest\.(?:raises|warns)\b|\.assert_\w+\(`),
		skips:   regexp.MustCompile(`@(?:pytest\.mark\.(?:skip|skipif|xfail)|unittest\.(?:skip\w*|expectedFailure))|\bpytest\.(?:skip|xfail)\(|\.skipTest\(`),
	}
	jsLang = &lang{
		name:    "js",
		comment: regexp.MustCompile(`(?m)^[ \t]*//.*$`),
		block:   regexp.MustCompile(`(?s)/\*.*?\*/`),
		tests:   regexp.MustCompile("\\b(?:it|test)(?:\\.\\w+)*\\s*\\(\\s*(?:'([^']*)'|\"([^\"]*)\"|`([^`]*)`)"),
		asserts: regexp.MustCompile(`\bexpect\s*\(|\bassert(?:\.\w+)?\s*\(`),
		skips:   regexp.MustCompile(`\b(?:it|test|describe)\.(?:skip|only|todo|fails)\b|\bx(?:it|test|describe)\s*\(`),
	}
	// outputRe keeps Go's Example output marker when comment lines are dropped.
	outputRe = regexp.MustCompile(`^[ \t]*//[ \t]*(?:Unordered output|Output):`)
	// numberRe reads `KEY=75`, `key: 75`, `"key": 75,` and `key = "75%"`.
	numberRe = regexp.MustCompile(`^\s*["']?([A-Za-z_][\w.-]*)["']?\s*[:=]\s*["']?(-?\d+(?:\.\d+)?)%?["']?\s*,?\s*(?:(?:#|//).*)?$`)
	jsTestRe = regexp.MustCompile(`\.(?:test|spec)\.(?:js|jsx|ts|tsx|mjs|cjs|mts|cts)$`)
	jsExtRe  = regexp.MustCompile(`\.(?:js|jsx|ts|tsx|mjs|cjs|mts|cts)$`)
)

type config struct {
	protect, tests, floors, ceilings []string
	asserts                          []*regexp.Regexp
}

type finding struct{ kind, path, detail string }

func (f finding) key() string { return f.kind + ":" + f.path }

type change struct {
	status   byte // A, M, D or R
	old, new string
}

// repo runs git in one working tree.
type repo struct{ root string }

func (r repo) git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// show returns a file's content at a commit, and false when it is absent.
func (r repo) show(commit, file string) (string, bool) {
	out, err := r.git("show", commit+":"+file)
	if err != nil {
		return "", false
	}
	return string(out), true
}

func main() {
	base := flag.String("base", "", "ref the change is compared against (default: origin/HEAD, origin/main, origin/master, main, master)")
	cfg := flag.String("config", "testguard.conf", "configuration file, read from the merge base")
	approved := flag.String("approved", os.Getenv("TESTGUARD_APPROVED"), "comma-separated finding keys or globs a person approved")
	flag.Parse()
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "testguard:", err)
		os.Exit(2)
	}
	os.Exit(run(wd, *base, *cfg, *approved, os.Stdout, os.Stderr))
}

func run(dir, base, cfgPath, approved string, stdout, stderr io.Writer) int {
	top, err := repo{dir}.git("rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Fprintln(stderr, "testguard:", err)
		return 2
	}
	r := repo{strings.TrimSpace(string(top))}
	mb, err := r.mergeBase(base)
	if err != nil {
		fmt.Fprintln(stderr, "testguard:", err)
		return 2
	}
	findings, err := r.check(mb, cfgPath, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "testguard:", err)
		return 2
	}
	open := 0
	for _, f := range findings {
		mark := ""
		if isApproved(f.key(), approved) {
			mark = " (approved)"
		} else {
			open++
		}
		fmt.Fprintf(stdout, "testguard: %s: %s%s\n", f.key(), f.detail, mark)
	}
	fmt.Fprintf(stdout, "testguard: %d finding(s) against %.12s, %d approved\n", len(findings), mb, len(findings)-open)
	if open > 0 {
		fmt.Fprintln(stdout, "testguard: a person approves a finding by its key; nothing in the change itself can")
		return 1
	}
	return 0
}

// mergeBase resolves the commit the change is judged against. It fails,
// rather than falling back to HEAD, when no base can be found: comparing a
// tree with itself would pass every change.
func (r repo) mergeBase(base string) (string, error) {
	candidates := []string{base}
	if base == "" {
		candidates = []string{"origin/HEAD", "origin/main", "origin/master", "main", "master"}
	}
	for _, c := range candidates {
		if _, err := r.git("rev-parse", "--verify", "--quiet", c+"^{commit}"); err != nil {
			continue
		}
		out, err := r.git("merge-base", "HEAD", c)
		if err != nil {
			return "", fmt.Errorf("no merge base with %s (a shallow clone? fetch the base branch with full history): %w", c, err)
		}
		return strings.TrimSpace(string(out)), nil
	}
	return "", fmt.Errorf("no base ref found among %s; pass -base", strings.Join(candidates, ", "))
}

func (r repo) check(mb, cfgPath string, notes io.Writer) ([]finding, error) {
	cfgText, atBase := r.show(mb, cfgPath)
	if !atBase {
		if b, err := os.ReadFile(filepath.Join(r.root, cfgPath)); err == nil {
			cfgText = string(b)
			fmt.Fprintf(notes, "testguard: %s is new in this change; using the working copy this once\n", cfgPath)
		}
	}
	cfg, err := parseConfig(cfgText)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", cfgPath, err)
	}
	cfg.protect = append(cfg.protect, cfgPath, selfDir)
	changes, err := r.changes(mb)
	if err != nil {
		return nil, err
	}

	var out []finding
	add := func(kind, p, detail string) { out = append(out, finding{kind, p, detail}) }
	type side struct {
		names   map[string]int
		asserts int
	}
	type fileDiff struct {
		c        change
		old, new side
	}
	var diffs []fileDiff
	removed, added := map[string]int{}, map[string]int{} // language + name, across the change
	oldTotal, newTotal := 0, 0

	for _, c := range changes {
		for i, p := range []string{c.old, c.new} {
			if p != "" && (i == 0 || p != c.old) && matchAny(cfg.protect, p) {
				add("protected-path", p, "changed; it is protected at the merge base")
			}
		}
		if p := c.old; p != "" {
			if matchAny(cfg.floors, p) || matchAny(cfg.ceilings, p) {
				oldText, _ := r.show(mb, p)
				newText := r.read(c.new)
				if matchAny(cfg.floors, p) {
					for _, d := range weakened(oldText, newText, false) {
						add("lowered-floor", p, d)
					}
				}
				if matchAny(cfg.ceilings, p) {
					for _, d := range weakened(oldText, newText, true) {
						add("raised-ceiling", p, d)
					}
				}
			}
		}
		oldLang, newLang := cfg.langOf(c.old), cfg.langOf(c.new)
		if oldLang == nil && newLang == nil {
			if c.status == 'D' && cfg.isTest(c.old) {
				add("deleted-test-file", c.old, "test file deleted")
			}
			continue
		}
		d := fileDiff{c: c}
		oldSkips, newSkips := 0, 0
		if oldLang != nil {
			text, _ := r.show(mb, c.old)
			d.old.names, d.old.asserts, oldSkips = oldLang.measure(text, cfg.asserts)
		}
		if newLang != nil {
			d.new.names, d.new.asserts, newSkips = newLang.measure(r.read(c.new), cfg.asserts)
		}
		if newSkips > oldSkips {
			add("new-skip", c.new, fmt.Sprintf("skip, expected-failure or focus markers %d -> %d", oldSkips, newSkips))
		}
		for n, k := range d.old.names {
			if gone := k - d.new.names[n]; gone > 0 {
				removed[oldLang.name+" "+n] += gone
			}
		}
		for n, k := range d.new.names {
			if extra := k - d.old.names[n]; extra > 0 {
				added[newLang.name+" "+n] += extra
			}
		}
		oldTotal += d.old.asserts
		newTotal += d.new.asserts
		diffs = append(diffs, d)
	}

	// A test that left one file and arrived in another was moved, not removed.
	for _, d := range diffs {
		if d.old.names == nil {
			continue
		}
		l := cfg.langOf(d.c.old).name
		var gone []string
		for n, k := range d.old.names {
			if k > d.new.names[n] && removed[l+" "+n] > added[l+" "+n] {
				gone = append(gone, n)
			}
		}
		sort.Strings(gone)
		switch {
		case d.c.status == 'D' && (len(gone) > 0 || len(d.old.names) == 0):
			add("deleted-test-file", d.c.old, "test file deleted; gone: "+strings.Join(gone, ", "))
		case len(gone) > 0:
			add("removed-test", d.c.old, "removed: "+strings.Join(gone, ", "))
		}
		if d.c.status != 'D' && d.new.asserts < d.old.asserts && newTotal < oldTotal {
			add("fewer-assertions", d.c.new, fmt.Sprintf("assertions %d -> %d (change as a whole %d -> %d)", d.old.asserts, d.new.asserts, oldTotal, newTotal))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].key() != out[j].key() {
			return out[i].key() < out[j].key()
		}
		return out[i].detail < out[j].detail
	})
	return out, nil
}

// read returns a working-tree file, or "" when it is gone or unreadable.
func (r repo) read(p string) string {
	if p == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(r.root, p))
	if err != nil {
		return ""
	}
	return string(b)
}

// changes lists what differs between the merge base and the working tree,
// staged or not, and the untracked files git would add.
func (r repo) changes(mb string) ([]change, error) {
	out, err := r.git("diff", "--name-status", "-M", "-z", mb)
	if err != nil {
		return nil, err
	}
	fields := strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")
	var cs []change
	for i := 0; i < len(fields) && fields[i] != ""; i++ {
		st := fields[i][0]
		switch st {
		case 'R', 'C':
			if i+2 >= len(fields) {
				return nil, errors.New("unexpected git diff output")
			}
			old := fields[i+1]
			if st == 'C' {
				old = ""
			}
			cs = append(cs, change{status: 'R', old: old, new: fields[i+2]})
			i += 2
		case 'D':
			cs = append(cs, change{status: 'D', old: fields[i+1]})
			i++
		case 'A':
			cs = append(cs, change{status: 'A', new: fields[i+1]})
			i++
		default: // M, T
			cs = append(cs, change{status: 'M', old: fields[i+1], new: fields[i+1]})
			i++
		}
	}
	out, err = r.git("ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	for _, p := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if p != "" {
			cs = append(cs, change{status: 'A', new: p})
		}
	}
	return cs, nil
}

func parseConfig(text string) (*config, error) {
	cfg := &config{}
	sc := bufio.NewScanner(strings.NewReader(text))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		word, arg, _ := strings.Cut(line, " ")
		arg = strings.TrimSpace(arg)
		if arg == "" {
			return nil, fmt.Errorf("line %d: %q needs an argument", n, word)
		}
		switch word {
		case "protect":
			cfg.protect = append(cfg.protect, arg)
		case "test":
			cfg.tests = append(cfg.tests, arg)
		case "floor":
			cfg.floors = append(cfg.floors, arg)
		case "ceiling":
			cfg.ceilings = append(cfg.ceilings, arg)
		case "assert":
			re, err := regexp.Compile(arg)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", n, err)
			}
			cfg.asserts = append(cfg.asserts, re)
		default:
			return nil, fmt.Errorf("line %d: unknown directive %q", n, word)
		}
	}
	return cfg, nil
}

// isTest reports whether a path is a test file by convention or by a `test`
// line in the configuration.
func (c *config) isTest(p string) bool {
	if p == "" {
		return false
	}
	b := path.Base(p)
	return strings.HasSuffix(b, "_test.go") ||
		strings.HasSuffix(b, "_test.py") || (strings.HasPrefix(b, "test_") && strings.HasSuffix(b, ".py")) ||
		jsTestRe.MatchString(b) || matchAny(c.tests, p)
}

// langOf returns the patterns for a test file, or nil when the path is not a
// test file or its language is not one this program reads.
func (c *config) langOf(p string) *lang {
	if !c.isTest(p) {
		return nil
	}
	switch {
	case strings.HasSuffix(p, ".go"):
		return goLang
	case strings.HasSuffix(p, ".py"):
		return pyLang
	case jsExtRe.MatchString(p):
		return jsLang
	}
	return nil
}

// measure counts the named tests, assertions and skip markers in a file.
// Comments are dropped first, so commenting a test out counts as removing it.
func (l *lang) measure(text string, extra []*regexp.Regexp) (names map[string]int, asserts, skips int) {
	if l.block != nil {
		text = l.block.ReplaceAllString(text, "")
	}
	text = l.comment.ReplaceAllStringFunc(text, func(line string) string {
		if l == goLang && outputRe.MatchString(line) {
			return line
		}
		return ""
	})
	names = map[string]int{}
	for _, m := range l.tests.FindAllStringSubmatch(text, -1) {
		for _, g := range m[1:] {
			if g != "" {
				names[g]++
				break
			}
		}
	}
	asserts = len(l.asserts.FindAllStringIndex(text, -1))
	for _, re := range extra {
		asserts += len(re.FindAllStringIndex(text, -1))
	}
	return names, asserts, len(l.skips.FindAllStringIndex(text, -1))
}

// weakened compares the numbers in a threshold file. With higherIsWeaker
// false the file holds floors (coverage, a mutation score); true, ceilings
// (complexity, size, allowed warnings). A key that went away is weaker too.
func weakened(oldText, newText string, higherIsWeaker bool) []string {
	oldN, order := numbers(oldText)
	newN, _ := numbers(newText)
	var out []string
	for _, k := range order {
		was := oldN[k]
		now, ok := newN[k]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("%s removed (was %s)", k, fmtNum(was)))
		case higherIsWeaker && now > was, !higherIsWeaker && now < was:
			out = append(out, fmt.Sprintf("%s %s -> %s", k, fmtNum(was), fmtNum(now)))
		}
	}
	return out
}

// numbers returns each numeric setting by key. A key that repeats (the same
// name under two sections) is numbered in order of appearance.
func numbers(text string) (map[string]float64, []string) {
	vals := map[string]float64{}
	seen := map[string]int{}
	var order []string
	for _, line := range strings.Split(text, "\n") {
		m := numberRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		v, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			continue
		}
		k := m[1]
		seen[k]++
		if seen[k] > 1 {
			k = fmt.Sprintf("%s#%d", k, seen[k])
		}
		vals[k] = v
		order = append(order, k)
	}
	return vals, order
}

func fmtNum(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func isApproved(key, approved string) bool {
	for _, a := range strings.Split(approved, ",") {
		if a = strings.TrimSpace(a); a != "" && (a == key || match(a, key)) {
			return true
		}
	}
	return false
}

func matchAny(globs []string, p string) bool {
	for _, g := range globs {
		if match(g, p) {
			return true
		}
	}
	return false
}

// match reports whether a slash-separated path matches a glob. `**` matches
// any number of segments, a trailing slash means everything beneath, and a
// pattern with no slash matches a base name at any depth.
func match(glob, p string) bool {
	if strings.HasSuffix(glob, "/") {
		glob += "**"
	}
	if !strings.Contains(glob, "/") {
		ok, _ := path.Match(glob, path.Base(p))
		return ok
	}
	return matchSegs(strings.Split(glob, "/"), strings.Split(p, "/"))
}

func matchSegs(g, p []string) bool {
	if len(g) == 0 {
		return len(p) == 0
	}
	if g[0] == "**" {
		for i := 0; i <= len(p); i++ {
			if matchSegs(g[1:], p[i:]) {
				return true
			}
		}
		return false
	}
	if len(p) == 0 {
		return false
	}
	if ok, _ := path.Match(g[0], p[0]); !ok {
		return false
	}
	return matchSegs(g[1:], p[1:])
}
