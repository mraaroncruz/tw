package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func readStdin() string {
	info, _ := os.Stdin.Stat()
	if info.Mode()&os.ModeCharDevice != 0 {
		return ""
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(b), "\n")
}

func cmdEval(c *client, args []string) {
	fs := flag.NewFlagSet("eval", flag.ExitOnError)
	timeout := fs.Int("timeout", 30000, "")
	asJSON := fs.Bool("json", false, "")
	fs.Usage = func() {
		fmt.Print(`tw eval — Evaluate Elixir code in the running app

  tw eval [flags] <code>

  --timeout int   Max wait in ms (default 30000)
  --json          Return JSON-encoded result

  tw eval 'Enum.map(1..5, &(&1 * 2))'
  tw eval --json 'System.get_env()'
  echo 'IO.puts("hi")' | tw eval
`)
	}
	fs.Parse(args)

	code := strings.Join(fs.Args(), " ")
	if code == "" {
		code = readStdin()
	}
	if code == "" {
		fs.Usage()
		os.Exit(1)
	}

	params := map[string]any{"code": code, "timeout": *timeout}
	if *asJSON {
		params["json"] = true
	}

	out, err := c.callTool("project_eval", params)
	if err != nil {
		fatal(err.Error())
	}
	fmt.Println(out)
}

func cmdLogs(c *client, args []string) {
	fs := flag.NewFlagSet("logs", flag.ExitOnError)
	tail := fs.Int("tail", 20, "")
	level := fs.String("level", "", "")
	grep := fs.String("grep", "", "")
	fs.Usage = func() {
		fmt.Print(`tw logs — Fetch recent log entries

  tw logs [flags]

  --tail int      Number of entries (default 20)
  --level string  emergency|alert|critical|error|warning|notice|info|debug
  --grep string   Regex filter (case-insensitive)

  tw logs --tail 50
  tw logs --level error
  tw logs --level warning --grep timeout
`)
	}
	fs.Parse(args)

	params := map[string]any{"tail": *tail}
	if *level != "" {
		params["level"] = *level
	}
	if *grep != "" {
		params["grep"] = *grep
	}

	out, err := c.callTool("get_logs", params)
	if err != nil {
		fatal(err.Error())
	}
	fmt.Println(out)
}

func cmdDocs(c *client, args []string) {
	fs := flag.NewFlagSet("docs", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Print(`tw docs — Get module/function documentation

  tw docs <reference>

  reference    Module | Module.function | Module.function/arity | c:Module.callback

  tw docs Enum
  tw docs Enum.map/2
  tw docs c:GenServer.handle_call
`)
	}
	fs.Parse(args)

	if fs.NArg() == 0 {
		fs.Usage()
		os.Exit(1)
	}

	out, err := c.callTool("get_docs", map[string]any{"reference": fs.Arg(0)})
	if err != nil {
		fatal(err.Error())
	}
	fmt.Println(out)
}

func cmdSource(c *client, args []string) {
	fs := flag.NewFlagSet("source", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Print(`tw source — Get source file location

  tw source <reference>

  reference    Module | Module.function | Module.function/arity | dep:package

  tw source MyApp.Accounts
  tw source MyApp.Accounts.create_user/1
  tw source dep:phoenix
`)
	}
	fs.Parse(args)

	if fs.NArg() == 0 {
		fs.Usage()
		os.Exit(1)
	}

	out, err := c.callTool("get_source_location", map[string]any{"reference": fs.Arg(0)})
	if err != nil {
		fatal(err.Error())
	}
	fmt.Println(out)
}

func cmdSQL(c *client, args []string) {
	fs := flag.NewFlagSet("sql", flag.ExitOnError)
	repo := fs.String("repo", "", "")
	fs.Usage = func() {
		fmt.Print(`tw sql — Execute a SQL query (max 50 rows)

  tw sql [flags] <query>

  --repo string   Ecto repo module (default: first configured)

  tw sql 'SELECT count(*) FROM users'
  tw sql --repo MyApp.Repo 'SELECT id::text, email FROM users LIMIT 10'
  echo 'SELECT 1' | tw sql
`)
	}
	fs.Parse(args)

	query := strings.Join(fs.Args(), " ")
	if query == "" {
		query = readStdin()
	}
	if query == "" {
		fs.Usage()
		os.Exit(1)
	}

	params := map[string]any{"query": query}
	if *repo != "" {
		params["repo"] = *repo
	}

	out, err := c.callTool("execute_sql_query", params)
	if err != nil {
		fatal(err.Error())
	}
	fmt.Println(out)
}

func cmdSchemas(c *client, args []string) {
	fs := flag.NewFlagSet("schemas", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Print(`tw schemas — List all Ecto schemas in the project

  tw schemas
`)
	}
	fs.Parse(args)

	out, err := c.callTool("get_ecto_schemas", map[string]any{})
	if err != nil {
		fatal(err.Error())
	}
	fmt.Println(out)
}

func cmdSearch(c *client, args []string) {
	fs := flag.NewFlagSet("search", flag.ExitOnError)
	packages := fs.String("packages", "", "")
	fs.Usage = func() {
		fmt.Print(`tw search — Search HexDocs for package documentation

  tw search [flags] <query>

  --packages string   Comma-separated package filter (default: all project deps)

  tw search 'genserver timeout'
  tw search --packages phoenix,ecto 'associations'
`)
	}
	fs.Parse(args)

	if fs.NArg() == 0 {
		fs.Usage()
		os.Exit(1)
	}

	q := strings.Join(fs.Args(), " ")
	params := map[string]any{"q": q}
	if *packages != "" {
		params["packages"] = strings.Split(*packages, ",")
	}

	out, err := c.callTool("search_package_docs", params)
	if err != nil {
		fatal(err.Error())
	}
	fmt.Println(out)
}
