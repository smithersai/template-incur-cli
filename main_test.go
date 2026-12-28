package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smithersai/incur"
)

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

func TestGreetRequiresName(t *testing.T) {
	var out bytes.Buffer
	human := true
	err := newCLI().ServeWithOptions([]string{"greet"}, incur.ServeOptions{Stdout: &out, Human: &human})
	if err == nil || !strings.Contains(out.String(), "missing required argument <name>") {
		t.Fatalf("expected a missing name error, got err=%v output=%q", err, out.String())
	}
}

func TestCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "greet-cli.exe")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}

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
