package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/smithersai/incur"
)

func TestMain(m *testing.M) {
	// Incur switches to completion mode when the calling shell sets COMPLETE.
	if err := os.Unsetenv("COMPLETE"); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func greet(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	err := newCLI().ServeWithOptions(append([]string{"greet"}, args...), incur.ServeOptions{Stdout: &out})
	if err != nil {
		t.Fatalf("greet %q failed: %v\n%s", args, err, out.String())
	}
	return strings.TrimSpace(out.String())
}

func TestGreet(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"plain", []string{"Ada"}, "message: hello Ada"},
		{"shout", []string{"Ada", "--shout"}, "message: HELLO ADA"},
		{"preserves spaces and case", []string{"Zoë Smith"}, "message: hello Zoë Smith"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := greet(t, tc.args...); got != tc.want {
				t.Fatalf("greet %q = %q, want %q", tc.args, got, tc.want)
			}
		})
	}
}

func TestGreetJSON(t *testing.T) {
	out := greet(t, "Zoë Smith", "--shout", "--json")
	var result map[string]string
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("invalid JSON greeting %q: %v", out, err)
	}
	if len(result) != 1 || result["message"] != "HELLO ZOË SMITH" {
		t.Fatalf("unexpected greeting: %v", result)
	}
}

func TestGreetOutputSchema(t *testing.T) {
	var schema struct {
		Output incur.JSONSchema `json:"output"`
	}
	raw := greet(t, "--schema", "--format", "json")
	if err := json.Unmarshal([]byte(raw), &schema); err != nil {
		t.Fatal(err)
	}
	output := schema.Output
	message := output.Properties["message"]
	if output.Type != "object" || len(output.Required) != 1 || output.Required[0] != "message" ||
		message == nil || message.Type != "string" {
		t.Fatalf("unexpected greeting schema: %s", raw)
	}
}

func TestGreetRequiresName(t *testing.T) {
	var out bytes.Buffer
	human := true
	err := newCLI().ServeWithOptions([]string{"greet"}, incur.ServeOptions{Stdout: &out, Human: &human})
	if err == nil || !strings.Contains(out.String(), "missing required argument <name>") {
		t.Fatalf("expected a missing name error, got err=%v output=%q", err, out.String())
	}
}

func TestCompletionNames(t *testing.T) {
	var out bytes.Buffer
	if err := newCLI().ServeWithOptions([]string{"completions", "bash"}, incur.ServeOptions{Stdout: &out}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"template-incur-cli", "greet-cli", "greet-cli.exe"} {
		if !strings.Contains(out.String(), incur.Register(incur.ShellBash, name)) {
			t.Errorf("missing Bash completion for %s", name)
		}
	}
}

func TestCLI(t *testing.T) {
	name := "greet-cli"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(t.TempDir(), name)
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}

	t.Run("help uses the built executable name", func(t *testing.T) {
		out, err := exec.Command(binary, "greet", "--help").CombinedOutput()
		if err != nil || !strings.Contains(string(out), "Usage: "+name+" greet <name>") {
			t.Fatalf("greet --help: %v\n%s", err, out)
		}
	})

	t.Run("first run", func(t *testing.T) {
		out, err := exec.Command(binary, "greet", "Ada", "--shout", "--json").Output()
		if err != nil {
			t.Fatalf("greet Ada: %v\n%s", err, out)
		}
		var result map[string]string
		if err := json.Unmarshal(out, &result); err != nil {
			t.Fatalf("invalid JSON greeting %q: %v", out, err)
		}
		if len(result) != 1 || result["message"] != "HELLO ADA" {
			t.Fatalf("unexpected greeting: %v", result)
		}
	})

	t.Run("missing name", func(t *testing.T) {
		out, err := exec.Command(binary, "greet", "--json").CombinedOutput()
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 {
			t.Fatalf("expected exit code 1, got err=%v output=%q", err, out)
		}
		var result struct {
			Error struct{ Code, Message string }
		}
		if err := json.Unmarshal(out, &result); err != nil {
			t.Fatalf("invalid JSON error %q: %v", out, err)
		}
		if result.Error.Code != "VALIDATION_ERROR" || result.Error.Message != "missing required argument <name>" {
			t.Fatalf("unexpected error: %v", result.Error)
		}
	})
}

func BenchmarkGreet(b *testing.B) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"plain", []string{"greet", "Ada"}, "message: hello Ada"},
		{"json", []string{"greet", "Zoë Smith", "--shout", "--json"}, "HELLO ZOË SMITH"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var out bytes.Buffer
			opts := incur.ServeOptions{Stdout: &out}
			if err := newCLI().ServeWithOptions(tc.args, opts); err != nil {
				b.Fatal(err)
			}
			want := bytes.Clone(out.Bytes())
			if tc.name == "json" {
				var fields map[string]string
				if err := json.Unmarshal(want, &fields); err != nil || len(fields) != 1 || fields["message"] != tc.want {
					b.Fatalf("unexpected JSON: %q", want)
				}
			} else if strings.TrimSpace(string(want)) != tc.want {
				b.Fatalf("unexpected greeting: %q", want)
			}
			b.ReportAllocs()
			for b.Loop() {
				out.Reset()
				if err := newCLI().ServeWithOptions(tc.args, opts); err != nil || !bytes.Equal(out.Bytes(), want) {
					b.Fatalf("greet: %v, got %q, want %q", err, out.Bytes(), want)
				}
			}
		})
	}
}
