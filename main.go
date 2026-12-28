package main

import (
	"os"
	"strings"

	"github.com/smithersai/incur"
)

func main() {
	if err := newCLI().Serve(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}

func newCLI() *incur.Cli {
	cli := incur.New("template-incur-cli",
		incur.WithAliases("greet-cli", "greet-cli.exe"),
		incur.WithDescription("Agent-friendly CLI built with incur"),
		incur.WithVersion("0.1.0"),
	)

	cli.Command("greet", &incur.CommandDef{
		Description: "Greet someone by name",
		ArgsSchema: &incur.JSONSchema{
			Type: "object",
			Properties: map[string]*incur.JSONSchema{
				"name": {Type: "string", Description: "Name to greet"},
			},
			Required: []string{"name"},
			XOrder:   []string{"name"},
		},
		OptionsSchema: &incur.JSONSchema{
			Type: "object",
			Properties: map[string]*incur.JSONSchema{
				"shout": {Type: "boolean", Description: "Uppercase the greeting"},
			},
		},
		OutputSchema: &incur.JSONSchema{
			Type: "object",
			Properties: map[string]*incur.JSONSchema{
				"message": {Type: "string", Description: "Greeting for the supplied name"},
			},
			Required: []string{"message"},
		},
		Handler: func(ctx *incur.CommandContext) (any, error) {
			name := ctx.Args["name"].(string)
			message := "hello " + name
			if ctx.Options["shout"] == true {
				message = strings.ToUpper(message)
			}
			return map[string]any{"message": message}, nil
		},
	})

	return cli
}
