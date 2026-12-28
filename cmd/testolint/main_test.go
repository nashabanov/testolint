package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestCLIVersion(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "testolint")
	const tag = "v1.2.3"
	cmd := exec.Command("go", "build", "-buildvcs=false", "-ldflags=-X main.version="+tag, "-o", binary, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, arg := range []string{"-version", "--version"} {
		cmd := exec.Command(binary, arg)
		cmd.Dir = t.TempDir()
		if out, err := cmd.CombinedOutput(); err != nil || string(out) != "testolint "+tag+"\n" {
			t.Fatalf("%s: %v\n%s", arg, err, out)
		}
	}
}

func TestCLI(t *testing.T) {
	name := "testolint"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(t.TempDir(), name)
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, tc := range []struct {
		name, arg         string
		want              []string
		code, diagnostics int
		flags             []string
	}{
		{"fatal-default", "./testdata/fatal", nil, 0, 0, nil},
		{"fatal-off", "./testdata/fatal", nil, 0, 0, []string{"-disable=TESTO032"}},
		{"fatal-on", "./testdata/fatal", []string{"TESTO032:"}, 3, 1, []string{"-enable=TESTO032"}},
		{"skip-list", "./testdata/badskip", []string{"input.go:3:1", "//testolint:skip [ID]"}, 1, 0, nil},
		{"directive-unknown", "./testdata/badid", []string{"input.go:3:1", "TESTO999"}, 1, 0, nil},
		{"legacy-directive", "./testdata/legacy", []string{"input.go:3:1", "//testolint:skip"}, 1, 0, nil},
		{"directive-empty", "./testdata/badid", nil, 0, 0, []string{"-disable-all"}},
		{"sleep-default", "./testdata/sleep", []string{"TESTO007:", "TESTO027:", "(https://github.com/nashabanov/testolint/blob/main/docs/rules/TESTO027.md)"}, 3, 2, nil},
		{"sleep-disabled", "./testdata/sleep", []string{"TESTO007:"}, 3, 1, []string{"-disable=TESTO027"}},
		{"sleep-only", "./testdata/sleep", []string{"TESTO027:"}, 3, 1, []string{"-disable-all", "-enable=TESTO027"}},
		{"clean", "./clean", nil, 0, 0, nil},
		{"diagnostic", ".", []string{
			"suite_test.go:8:14: TESTO001:",
			"runs_test.go:12:2: TESTO013:",
			"runs_test.go:19:2: TESTO013:",
			"runs_test.go:25:17: TESTO012:",
			"runs_test.go:27:9: TESTO012:",
			"runs_test.go:28:51: TESTO012:",
			"coverage_test.go:14:8: TESTO014:",
			"coverage_test.go:15:2: TESTO016:",
			"coverage_test.go:28:27: TESTO015:",
			"coverage_test.go:43:2: TESTO017:",
			"execution_test.go:9:29: TESTO019:",
			"execution_test.go:10:36: TESTO019:",
			"execution_test.go:11:23: TESTO018:",
			"teardown_test.go:16:51: TESTO020:",
			"construction_test.go:11:2: TESTO021:",
			"construction_test.go:15:2: TESTO022:",
			"plugin_parent_test.go:11:5: TESTO024:",
			"empty_make_test.go:8:23: TESTO010:",
			"provider_test.go:13:15: TESTO023:",
		}, 3, 29, nil},
		{"selection-default", "./testdata/selection", []string{"TESTO006:", "TESTO012:", "TESTO018:", "TESTO019:", "TESTO021:", "TESTO022:"}, 3, 6, nil},
		{"selection-only", "./testdata/selection", []string{"selection_test.go:28:22: TESTO019:"}, 3, 1, []string{"-disable-all", "-enable=TESTO019"}},
		{"selection-policy", "./testdata/selection", []string{"selection_test.go:12:10: TESTO006:"}, 3, 1, []string{"-disable-all", "-enable=TESTO006"}},
		{"selection-empty", "./testdata/selection", nil, 0, 0, []string{"-disable-all"}},
		{"selection-disable", "./testdata/selection", []string{"selection_test.go:29:23: TESTO018:"}, 3, 1, []string{"-disable=TESTO006,TESTO012,TESTO019,TESTO021,TESTO022"}},
		{"help", "-h", []string{"Usage: testolint"}, 0, 0, nil},
		{"long-help", "--help", []string{"Usage: testolint"}, 0, 0, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, append(append([]string{}, tc.flags...), tc.arg)...)
			cmd.Dir = "../../plugin/golangci/testdata/integration"
			out, err := cmd.CombinedOutput()
			code := 0
			if exit, ok := errors.AsType[*exec.ExitError](err); ok {
				code = exit.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if code != tc.code || len(tc.want) == 0 && len(out) != 0 {
				t.Fatalf("exit=%d, want %d; output:\n%s", code, tc.code, out)
			}
			for _, match := range regexp.MustCompile(`(TESTO[0-9]{3}):[^\n]*`).FindAllStringSubmatch(string(out), -1) {
				url := "https://github.com/nashabanov/testolint/blob/main/docs/rules/" + match[1] + ".md"
				if strings.Count(match[0], url) != 1 || strings.Count(match[0], match[1]+":") != 1 {
					t.Errorf("invalid diagnostic link: %s", match[0])
				}
			}
			for _, want := range tc.want {
				if !strings.Contains(string(out), want) {
					t.Errorf("missing %q in output:\n%s", want, out)
				}
			}
			if count := len(regexp.MustCompile(`TESTO[0-9]{3}:`).FindAll(out, -1)); count != tc.diagnostics {
				t.Errorf("diagnostics=%d, want %d; output:\n%s", count, tc.diagnostics, out)
			}
			if tc.name == "diagnostic" {
				repeat := exec.Command(binary, append(append([]string{}, tc.flags...), tc.arg)...)
				repeat.Dir = cmd.Dir
				repeated, repeatErr := repeat.CombinedOutput()
				var exit *exec.ExitError
				if !errors.As(repeatErr, &exit) || exit.ExitCode() != tc.code || string(repeated) != string(out) {
					t.Fatalf("diagnostics changed between runs: %v\n%s", repeatErr, repeated)
				}
			}
		})
	}
}

func TestCLIInvalidConfiguration(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "testolint")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, tc := range []struct {
		name  string
		flags []string
		want  string
	}{
		{"unknown", []string{"-enable=TESTO999"}, "unknown rule"},
		{"malformed", []string{"-enable=TESTO019,"}, "empty rule ID"},
		{"duplicate", []string{"-enable=TESTO019,TESTO019"}, "duplicate rule"},
		{"conflict", []string{"-enable=TESTO019", "-disable=TESTO019"}, "both enable and disable"},
		{"reverse conflict", []string{"-disable=TESTO019", "-enable=TESTO019"}, "both enable and disable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, append(tc.flags, "./does-not-exist")...)
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), tc.want) || strings.Contains(string(out), "matched no packages") {
				t.Fatalf("expected configuration error %q before loading: %v\n%s", tc.want, err, out)
			}
		})
	}
}

func TestPhaseCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "testolint")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	style := `{"actions":[{"package":"testolint-style-integration/phases","function":"action"}],"assertions":[{"package":"testolint-style-integration/phases","function":"verify"}]}`
	for _, tc := range []struct {
		name  string
		flags []string
		count int
	}{
		{"default", nil, 1},
		{"strict", []string{"-phase-order-strict=true"}, 4},
		{"relaxed", []string{"-phase-order-strict=false"}, 1},
		{"json-relaxed", []string{"-style-config=" + strings.TrimSuffix(style, "}") + `,"phases":{"strict":false}}`}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"-disable-all", "-enable=TESTO030"}
			if tc.name != "json-relaxed" {
				args = append(args, "-style-config="+style)
			}
			args = append(args, tc.flags...)
			args = append(args, "./phases")
			cmd := exec.Command(binary, args...)
			cmd.Dir = "../../plugin/golangci/testdata/integration/testdata/style"
			out, err := cmd.CombinedOutput()
			exit, ok := errors.AsType[*exec.ExitError](err)
			if !ok || exit.ExitCode() != 3 || strings.Count(string(out), "TESTO030:") != tc.count {
				t.Fatalf("err=%v output=%s", err, out)
			}
		})
	}
}

func TestAssertionCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "testolint")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	cmd := exec.Command(binary, "-disable-all", "-enable=TESTO031", "./assertions")
	cmd.Dir = "../../plugin/golangci/testdata/integration/testdata/style"
	out, err := cmd.CombinedOutput()
	exit, ok := errors.AsType[*exec.ExitError](err)
	if !ok || exit.ExitCode() != 3 || strings.Count(string(out), "TESTO031:") != 4 {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestOperationPatternsCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "testolint")
	build := exec.Command("go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, tc := range []struct {
		name, style string
		conflict    bool
	}{
		{"ignore", `{"phases":{"strict":true},"actions":[{"package":"testolint-style-integration/operation_ignore","function":"action"},{"package":"testolint-style-integration/operation_ignore/remote/...","function":"*"}],"assertions":[{"package":"testolint-style-integration/operation_ignore","function":"verify"}],"ignore":[{"package":"testolint-style-integration/operation_ignore","function":"ignored"},{"package":"testolint-style-integration/operation_ignore/remote","function":"Ignored"}]}`, false},
		{"conflict", `{"actions":[{"package":"testolint-style-integration/operation_ignore/...","function":"*"}],"ignore":[{"package":"testolint-style-integration/...","function":"*"}]}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, "-disable-all", "-enable=TESTO029,TESTO030,TESTO031", "-style-config="+tc.style, "./operation_ignore/...")
			cmd.Dir = "../../plugin/golangci/testdata/integration/testdata/style"
			out, err := cmd.CombinedOutput()
			if tc.conflict {
				if err == nil || !strings.Contains(string(out), "conflicting operation patterns") {
					t.Fatalf("%v: %s", err, out)
				}
				return
			}
			exit, ok := errors.AsType[*exec.ExitError](err)
			if !ok || exit.ExitCode() != 3 || strings.Count(string(out), "TESTO029:") != 3 || strings.Count(string(out), "TESTO030:") != 1 || strings.Contains(string(out), "TESTO031:") {
				t.Fatalf("%v: %s", err, out)
			}
		})
	}
}

func TestHelperCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "testolint")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	cmd := exec.Command(binary, "-disable-all", "-enable=TESTO028,TESTO029,TESTO031,TESTO032", `-style-config={"header":{"required":[["Title"]]},"actions":[{"package":"testolint-style-integration/helpers","function":"action"}]}`, "./helpers")
	cmd.Dir = "../../plugin/golangci/testdata/integration/testdata/style"
	out, err := cmd.CombinedOutput()
	exit, ok := errors.AsType[*exec.ExitError](err)
	if !ok || exit.ExitCode() != 3 {
		t.Fatalf("%v: %s", err, out)
	}
	if !strings.Contains(string(out), "call to middle") || !strings.Contains(string(out), "call to leaf") || !strings.Contains(string(out), "Testo Fatal terminates") {
		t.Errorf("missing helper path: %s", out)
	}
	for _, id := range []string{"TESTO028", "TESTO029", "TESTO031", "TESTO032"} {
		if strings.Count(string(out), id+":") != 1 {
			t.Errorf("expected one %s: %s", id, out)
		}
	}
}
