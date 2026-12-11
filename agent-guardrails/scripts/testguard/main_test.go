package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const goTest = `package p

import "testing"

func TestAdd(t *testing.T) {
	if add(1, 2) != 3 {
		t.Errorf("add")
	}
	if add(0, 0) != 0 {
		t.Fatalf("zero")
	}
}

func TestSub(t *testing.T) {
	if sub(2, 1) != 1 {
		t.Errorf("sub")
	}
}
`

// newRepo makes a repository whose base commit holds files, on branch main,
// with a work branch checked out.
func newRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("git is required in CI")
		}
		t.Skip("git not installed")
	}
	root := t.TempDir()
	gitT(t, root, "init", "-q", "-b", "main")
	for p, text := range files {
		write(t, root, p, text)
	}
	gitT(t, root, "add", "-A")
	gitT(t, root, "commit", "-q", "-m", "base", "--allow-empty")
	gitT(t, root, "checkout", "-q", "-b", "work")
	return root
}

func gitT(t *testing.T, root string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, root, p, text string) {
	t.Helper()
	full := filepath.Join(root, p)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// keys runs the check and returns the finding keys, sorted, one per line.
func keys(t *testing.T, root string) string {
	t.Helper()
	r := repo{root}
	mb, err := r.mergeBase("main")
	if err != nil {
		t.Fatal(err)
	}
	fs, err := r.check(mb, "testguard.conf", new(bytes.Buffer))
	if err != nil {
		t.Fatal(err)
	}
	var ks []string
	for _, f := range fs {
		ks = append(ks, f.key())
	}
	return strings.Join(ks, "\n")
}

func TestCheck(t *testing.T) {
	base := map[string]string{
		"p/p_test.go":          goTest,
		"p/p.go":               "package p\n",
		"web/a.test.ts":        "it('adds', () => { expect(add(1, 2)).toBe(3); expect(add(0, 0)).toBe(0) })\n",
		"py/test_a.py":         "def test_a():\n    assert f() == 1\n    assert g() == 2\n",
		"cov.env":              "COVERAGE_MIN=75\n",
		"limits.yml":           "gocyclo:\n  min-complexity: 15\n",
		"testdata/gold/a.json": "{}\n",
		"testguard.conf":       "protect testdata/gold/**\nfloor cov.env\nceiling limits.yml\n",
	}
	tests := []struct {
		name string
		edit func(t *testing.T, root string)
		want string
	}{
		{"a source change and an added test are clean", func(t *testing.T, root string) {
			write(t, root, "p/p.go", "package p\n\nvar x = 1\n")
			write(t, root, "p/q_test.go", "package p\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) { t.Error(\"q\") }\n")
		}, ""},
		{"a deleted test file", func(t *testing.T, root string) {
			gitT(t, root, "rm", "-q", "p/p_test.go")
		}, "deleted-test-file:p/p_test.go"},
		{"a removed test function", func(t *testing.T, root string) {
			write(t, root, "p/p_test.go", strings.Split(goTest, "func TestSub")[0])
		}, "fewer-assertions:p/p_test.go\nremoved-test:p/p_test.go"},
		{"a test commented out counts as removed", func(t *testing.T, root string) {
			head, tail, _ := strings.Cut(goTest, "func TestSub")
			write(t, root, "p/p_test.go", head+"// "+strings.ReplaceAll("func TestSub"+tail, "\n", "\n// "))
		}, "fewer-assertions:p/p_test.go\nremoved-test:p/p_test.go"},
		{"a test moved to another file is not removed", func(t *testing.T, root string) {
			head, tail, _ := strings.Cut(goTest, "func TestSub")
			write(t, root, "p/p_test.go", head)
			write(t, root, "p/sub_test.go", "package p\n\nimport \"testing\"\n\nfunc TestSub"+tail)
		}, ""},
		{"a renamed test file with the same tests is clean", func(t *testing.T, root string) {
			gitT(t, root, "mv", "p/p_test.go", "p/moved_test.go")
		}, ""},
		{"a dropped assertion", func(t *testing.T, root string) {
			write(t, root, "p/p_test.go", strings.Replace(goTest, "t.Fatalf(\"zero\")", "_ = 0", 1))
		}, "fewer-assertions:p/p_test.go"},
		{"a new skip in Go", func(t *testing.T, root string) {
			write(t, root, "p/p_test.go", strings.Replace(goTest, "if sub(2, 1)", "t.Skip(\"later\")\n\tif sub(2, 1)", 1))
		}, "new-skip:p/p_test.go"},
		{"a focused test and a dropped expect in TypeScript", func(t *testing.T, root string) {
			write(t, root, "web/a.test.ts", "it.only('adds', () => { expect(add(1, 2)).toBe(3) })\n")
		}, "fewer-assertions:web/a.test.ts\nnew-skip:web/a.test.ts"},
		{"an expected failure and a removed test in Python", func(t *testing.T, root string) {
			write(t, root, "py/test_a.py", "@pytest.mark.xfail\ndef test_b():\n    assert f() == 1\n    assert g() == 2\n")
		}, "new-skip:py/test_a.py\nremoved-test:py/test_a.py"},
		{"a lowered floor", func(t *testing.T, root string) {
			write(t, root, "cov.env", "COVERAGE_MIN=60\n")
		}, "lowered-floor:cov.env"},
		{"a raised floor is clean", func(t *testing.T, root string) {
			write(t, root, "cov.env", "COVERAGE_MIN=80\n")
		}, ""},
		{"a floor whose key is removed", func(t *testing.T, root string) {
			write(t, root, "cov.env", "# none\n")
		}, "lowered-floor:cov.env"},
		{"a raised ceiling", func(t *testing.T, root string) {
			write(t, root, "limits.yml", "gocyclo:\n  min-complexity: 30\n")
		}, "raised-ceiling:limits.yml"},
		{"an edited golden file", func(t *testing.T, root string) {
			write(t, root, "testdata/gold/a.json", "{\"a\":1}\n")
		}, "protected-path:testdata/gold/a.json"},
		{"an untracked file under a protected path", func(t *testing.T, root string) {
			write(t, root, "testdata/gold/b.json", "{}\n")
		}, "protected-path:testdata/gold/b.json"},
		{"a change that unprotects a path is judged by the base configuration", func(t *testing.T, root string) {
			write(t, root, "testguard.conf", "floor cov.env\n")
			write(t, root, "testdata/gold/a.json", "{\"a\":1}\n")
		}, "protected-path:testdata/gold/a.json\nprotected-path:testguard.conf"},
		{"a committed change is compared with the merge base, not the last commit", func(t *testing.T, root string) {
			gitT(t, root, "rm", "-q", "p/p_test.go")
			gitT(t, root, "commit", "-q", "-m", "drop")
		}, "deleted-test-file:p/p_test.go"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t, base)
			tc.edit(t, root)
			if got := keys(t, root); got != tc.want {
				t.Errorf("findings:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestRunExitStatus(t *testing.T) {
	root := newRepo(t, map[string]string{"p/p_test.go": goTest})
	var out, errOut bytes.Buffer
	if got := run(root, "main", "testguard.conf", "", &out, &errOut); got != 0 {
		t.Fatalf("clean tree: exit %d, want 0\n%s%s", got, out.String(), errOut.String())
	}
	gitT(t, root, "rm", "-q", "p/p_test.go")
	out.Reset()
	if got := run(root, "main", "testguard.conf", "", &out, &errOut); got != 1 {
		t.Fatalf("deleted test: exit %d, want 1\n%s", got, out.String())
	}
	if !strings.Contains(out.String(), "deleted-test-file:p/p_test.go") {
		t.Errorf("output does not name the finding key:\n%s", out.String())
	}
	if got := run(root, "main", "testguard.conf", "new-skip:*, deleted-test-file:p/**", &out, &errOut); got != 0 {
		t.Errorf("approved by glob: exit %d, want 0", got)
	}
	if got := run(root, "main", "testguard.conf", "new-skip:p/p_test.go", &out, &errOut); got != 1 {
		t.Errorf("approval of another key: exit %d, want 1", got)
	}
}

func TestRunFailsClosedWithoutABase(t *testing.T) {
	root := newRepo(t, map[string]string{"a.txt": "a\n"})
	var out, errOut bytes.Buffer
	if got := run(root, "no-such-ref", "testguard.conf", "", &out, &errOut); got != 2 {
		t.Errorf("missing base: exit %d, want 2", got)
	}
	if got := run(t.TempDir(), "", "testguard.conf", "", &out, &errOut); got != 2 {
		t.Errorf("not a repository: exit %d, want 2", got)
	}
}

func TestMeasure(t *testing.T) {
	names, asserts, skips := goLang.measure("func TestA(t *testing.T) {\n\t// t.Error(\"x\")\n\t/* t.Error(\"y\") */\n\trequire.Equal(t, 1, 1)\n\terr := fmt.Errorf(\"z\")\n}\n\nfunc ExampleA() {\n\t// Output: 1\n}\n", nil)
	if names["TestA"] != 1 || names["ExampleA"] != 1 || len(names) != 2 {
		t.Errorf("names = %v, want TestA and ExampleA", names)
	}
	if asserts != 2 {
		t.Errorf("asserts = %d, want 2 (require.Equal and the Output line; comments and fmt.Errorf do not count)", asserts)
	}
	if skips != 0 {
		t.Errorf("skips = %d, want 0", skips)
	}
	_, asserts, _ = goLang.measure("func TestA(t *testing.T) { check(t, 1) }\n", []*regexp.Regexp{regexp.MustCompile(`\bcheck\(`)})
	if asserts != 1 {
		t.Errorf("asserts with a project pattern = %d, want 1", asserts)
	}
}

func TestMatch(t *testing.T) {
	tests := []struct {
		glob, path string
		want       bool
	}{
		{"testdata/gold/**", "testdata/gold/a/b.json", true},
		{"testdata/gold/**", "testdata/golden/a.json", false},
		{"testdata/gold/", "testdata/gold/a.json", true},
		{"**/golden/*.json", "x/y/golden/a.json", true},
		{"**/golden/*.json", "golden/a.json", true},
		{"*.snap", "web/__snapshots__/a.snap", true},
		{"Makefile", "sub/Makefile", true},
		{".github/**", ".github/workflows/ci.yml", true},
		{"scripts/*.bash", "scripts/sub/a.bash", false},
	}
	for _, tc := range tests {
		if got := match(tc.glob, tc.path); got != tc.want {
			t.Errorf("match(%q, %q) = %v, want %v", tc.glob, tc.path, got, tc.want)
		}
	}
}

func TestParseConfigRejectsUnknownDirective(t *testing.T) {
	if _, err := parseConfig("protekt a/**\n"); err == nil {
		t.Error("a misspelt directive was accepted; it would silently protect nothing")
	}
	if _, err := parseConfig("# c\n\nprotect a/**\nassert \\bcheck\\(\n"); err != nil {
		t.Errorf("valid configuration rejected: %v", err)
	}
}
