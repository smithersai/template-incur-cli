package main

import (
	"bytes"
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
	if !strings.Contains(out.String(), "message: hello Ada") {
		t.Fatalf("expected greeting, got: %s", out.String())
	}
}

func TestGreetShout(t *testing.T) {
	var out bytes.Buffer
	err := newCLI().ServeWithOptions([]string{"greet", "Ada", "--shout"}, incur.ServeOptions{Stdout: &out})
	if err != nil {
		t.Fatalf("ServeWithOptions(shout) error = %v", err)
	}
	if !strings.Contains(out.String(), "message: HELLO ADA") {
		t.Fatalf("expected shouted greeting, got: %s", out.String())
	}
}
