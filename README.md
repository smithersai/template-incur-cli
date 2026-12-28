# template-incur-cli

Agent-friendly CLI application built with the [incur](https://github.com/smithersai/incur) Go framework. Ships with a working `greet` command and tests.

## First run

Install [Go](https://go.dev/doc/install) 1.25.0 or newer. From the repository root, run

```sh
go mod download
go build -o greet-cli .
./greet-cli greet Ada --shout --json
```

On Windows, build with `go build -o greet-cli.exe .` and run
`.\greet-cli.exe greet Ada --shout --json`. On either platform, the greeting
exits successfully and prints this JSON object.

```json
{
  "message": "HELLO ADA"
}
```

Pass a multiword name as one argument, as in `./greet-cli greet "Ada Lovelace"`.
The parser uses only the first positional argument.

Run `./greet-cli greet --help` for usage and `./greet-cli greet --schema --format json`
for the input and output schemas. The output schema requires a string field
named `message`. With `--json --full-output`, read it at `data.message`.
If you see `missing required argument`, supply a name after `greet`.

Run `go test ./...` to check the greeting and error handling.

## Benchmark

Run `go test -run '^$' -bench '^BenchmarkGreet$' -benchmem -count=5`.
Each operation creates a CLI, parses arguments, runs the greeting and checks
its output in a reused memory buffer. The two cases cover plain text and a
Unicode name with `--shout --json`. Compare the median time (ns/op), allocated
bytes (B/op) and allocations (allocs/op) with the same Go version and machine.
The measurements exclude starting a process.
