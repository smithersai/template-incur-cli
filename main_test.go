package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/smithersai/incur"
)

func TestGreet(t *testing.T) {
	var out bytes.Buffer
	err := newCLI().ServeWithOptions([]string{"greet", "Ada"}, incur.ServeOptions{Stdout: &out})
	if err != nil {
		t.Fatalf("ServeWithOptions() error = %v", err)
	}
	if strings.TrimSpace(out.String()) != "message: hello Ada" {
		t.Fatalf("expected greeting, got: %s", out.String())
	}
}

func TestGreetShout(t *testing.T) {
	var out bytes.Buffer
	err := newCLI().ServeWithOptions([]string{"greet", "Ada", "--shout"}, incur.ServeOptions{Stdout: &out})
	if err != nil {
		t.Fatalf("ServeWithOptions(shout) error = %v", err)
	}
	if strings.TrimSpace(out.String()) != "message: HELLO ADA" {
		t.Fatalf("expected shouted greeting, got: %s", out.String())
	}
}

func TestGreetJSON(t *testing.T) {
	var out bytes.Buffer
	err := newCLI().ServeWithOptions([]string{"greet", "Zoë Smith", "--shout", "--json"}, incur.ServeOptions{Stdout: &out})
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]string
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON greeting: %v", err)
	}
	if len(result) != 1 || result["message"] != "HELLO ZOË SMITH" {
		t.Fatalf("unexpected greeting: %v", result)
	}
}
