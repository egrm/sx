package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	var filtered []string
	for _, a := range args {
		if a == "--json" {
			jsonOutput = true
		} else if a == "--human" {
		} else {
			filtered = append(filtered, a)
		}
	}
	args = filtered

	if len(args) == 0 {
		cmdHelp()
		return
	}

	var err error
	switch args[0] {
	case "engines":
		err = cmdEngines()
	case "categories":
		err = cmdCategories()
	case "config":
		err = cmdConfig(args[1:])
	case "help":
		cmdHelp()
	default:
		err = cmdSearch(args)
	}

	if err != nil {
		exitError(err)
	}
}

func cmdHelp() {
	fmt.Print(helpText)
}

const helpText = `sx - Agent-optimized SearXNG CLI

USAGE
  sx <query> [flags]          Search (default action)
  sx <command> [args...]      Subcommands

GLOBAL FLAGS
  --json     JSON output (default: Markdown)
  --human    Alias for default Markdown output

SEARCH FLAGS
  -n N          Max results (default: 10)
  -e engines    Comma-separated engine names
  -c category   Search category (default: general)
  -l lang       Language code (e.g. en, fr, de)
  -p N          Page number (default: 1)
  -t range      Time range: day, week, month, year
  -s N          Safe search: 0=off, 1=moderate, 2=strict (default: 0)

COMMANDS
  engines       List available search engines
  categories    List available categories
  config        Show current config
  config set url <url>   Set SearXNG instance URL
  help          Show this help

CONFIG
  SX_URL env var takes priority over config file.
  Config file: ~/.config/sx/config.json

OUTPUT
  Default: Markdown bullets to stdout. Errors: JSON to stderr.
  Use --json for structured output.

EXAMPLES
  sx "rust async patterns"
  sx "breaking news" -c news -n 5
  sx "site:github.com searxng" -e google
  sx "recent events" -t week
`
