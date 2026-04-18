package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

var usage = `tw — Tidewave CLI for inspecting Phoenix apps

  eval <code>            Evaluate Elixir code
  logs                   Fetch recent log entries
  docs <ref>             Get module/function documentation
  source <ref>           Get source file location
  sql <query>            Execute a SQL query
  schemas                List all Ecto schemas
  search <query>         Search HexDocs

  -u, --url URL          App URL (default $TIDEWAVE_URL or http://localhost:4000)
  -v, --version          Print version

Run 'tw <cmd> -h' for command details.
`

func main() {
	args := os.Args[1:]
	url := envOr("TIDEWAVE_URL", "http://localhost:4000")

	for len(args) > 0 && len(args[0]) > 0 && args[0][0] == '-' {
		switch args[0] {
		case "-u", "--url":
			if len(args) < 2 {
				fatal("--url requires a value")
			}
			url = args[1]
			args = args[2:]
		case "-h", "--help":
			fmt.Print(usage)
			return
		case "-v", "--version":
			fmt.Println("tw", version)
			return
		default:
			fatalf("unknown flag: %s", args[0])
		}
	}

	if len(args) == 0 {
		fmt.Print(usage)
		return
	}

	c := newClient(url + "/tidewave/mcp")

	switch args[0] {
	case "eval":
		cmdEval(c, args[1:])
	case "logs":
		cmdLogs(c, args[1:])
	case "docs":
		cmdDocs(c, args[1:])
	case "source":
		cmdSource(c, args[1:])
	case "sql":
		cmdSQL(c, args[1:])
	case "schemas":
		cmdSchemas(c, args[1:])
	case "search":
		cmdSearch(c, args[1:])
	default:
		fatalf("unknown command: %s\nRun 'tw -h' for usage.", args[0])
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "tw:", msg)
	os.Exit(1)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "tw: "+format+"\n", args...)
	os.Exit(1)
}
