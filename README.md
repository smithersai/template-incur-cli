# template-incur-cli

Agent-friendly CLI application built with the [incur](https://github.com/smithersai/incur) Go framework. Ships with a working `greet` command and tests.

## First run

Install [Go](https://go.dev/doc/install) 1.25.0 or newer. From the repository root, run

```sh
go mod download
go build -o greet-cli .
./greet-cli greet Ada --shout --json
```

The command exits successfully and prints this JSON object.

```json
{
  "message": "HELLO ADA"
}
```

If you see `missing required argument`, supply a name after `greet`.
Run `go test ./...` to check the greeting and error handling.
