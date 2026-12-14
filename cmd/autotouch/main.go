// Command autotouch provides a CLI wrapper for the Autotouch AI REST API.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	autotouch "github.com/Autotouch-AI/autotouch-go"
)

// version can be overridden at build time via -ldflags "-X main.version=...".
var version = autotouch.Version

const rootUsage = `autotouch - Command-line interface for the Autotouch AI REST API

Usage:
  autotouch <command> [subcommand] [flags]

Commands:
  auth check         Verify AUTOTOUCH_API_KEY and inspect granted scopes
  leads query        Search, filter, and paginate leads
  leads get <id>     Retrieve a single lead by ID
  companies query    Search, filter, and paginate companies
  companies get <id> Retrieve a single company by ID
  version            Print the CLI version
  help               Show this help message

Global Flags:
  -v, --version      Print the CLI version
  -h, --help         Show this help message

Environment:
  AUTOTOUCH_API_KEY  Developer API key (required for API requests)
  AUTOTOUCH_BASE_URL Optional API base URL override (default: https://app.autotouch.ai/api)

Docs:
  https://www.autotouch.ai/docs/api/quickstart
`

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, rootUsage)
		return 0
	}

	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprint(stdout, rootUsage)
		return 0
	case "-v", "--version", "version":
		fmt.Fprintf(stdout, "autotouch %s\n", version)
		return 0
	case "auth":
		return runAuth(ctx, args[1:], stdout, stderr)
	case "leads":
		return runLeads(ctx, args[1:], stdout, stderr)
	case "companies":
		return runCompanies(ctx, args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "autotouch: unknown command %q\n\nRun 'autotouch --help' for usage.\n", args[0])
		return 2
	}
}

func runAuth(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	const usage = `Usage:
  autotouch auth check [--base-url URL] [--timeout DURATION]

Verify AUTOTOUCH_API_KEY via GET /auth/check and print the JSON response.
`
	if len(args) == 0 || isHelpArg(args[0]) {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if args[0] != "check" {
		fmt.Fprintf(stderr, "autotouch auth: unknown subcommand %q\n\n%s", args[0], usage)
		return 2
	}

	fs := flag.NewFlagSet("auth check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	baseURL := fs.String("base-url", "", "Override API base URL (default: AUTOTOUCH_BASE_URL or https://app.autotouch.ai/api)")
	timeout := fs.Duration("timeout", autotouch.DefaultTimeout, "HTTP request timeout")
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "autotouch auth check: unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}

	client, err := newClient(*baseURL, *timeout)
	if err != nil {
		return printErr(stderr, err)
	}
	resp, err := client.Auth.Check(ctx)
	if err != nil {
		return printErr(stderr, err)
	}
	return writeJSON(stdout, stderr, resp)
}

func runLeads(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	const usage = `Usage:
  autotouch leads query [--search TEXT] [--limit N] [--cursor CURSOR] [--include-count] [--include-research-data] [--base-url URL] [--timeout DURATION]
  autotouch leads get <lead_id> [--base-url URL] [--timeout DURATION]

Manage and query leads through the Autotouch AI REST API.
`
	if len(args) == 0 || isHelpArg(args[0]) {
		fmt.Fprint(stdout, usage)
		return 0
	}

	switch args[0] {
	case "query":
		fs := flag.NewFlagSet("leads query", flag.ContinueOnError)
		fs.SetOutput(stderr)
		search := fs.String("search", "", "Free-text search query")
		limit := fs.Int("limit", 25, "Maximum number of leads to return")
		cursor := fs.String("cursor", "", "Pagination cursor from a previous query")
		includeCount := fs.Bool("include-count", false, "Include total_count in the response")
		includeResearch := fs.Bool("include-research-data", false, "Include research data columns in the response")
		baseURL := fs.String("base-url", "", "Override API base URL")
		timeout := fs.Duration("timeout", autotouch.DefaultTimeout, "HTTP request timeout")
		if err := fs.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		if fs.NArg() > 0 {
			fmt.Fprintf(stderr, "autotouch leads query: unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
			return 2
		}

		client, err := newClient(*baseURL, *timeout)
		if err != nil {
			return printErr(stderr, err)
		}
		req := &autotouch.QueryLeadsRequest{
			Search: *search,
			Limit:  *limit,
			Cursor: *cursor,
		}
		if *includeCount {
			req.IncludeCount = autotouch.Bool(true)
		}
		if *includeResearch {
			req.IncludeResearchData = autotouch.Bool(true)
		}
		resp, err := client.Leads.Query(ctx, req)
		if err != nil {
			return printErr(stderr, err)
		}
		return writeJSON(stdout, stderr, resp)

	case "get":
		fs := flag.NewFlagSet("leads get", flag.ContinueOnError)
		fs.SetOutput(stderr)
		baseURL := fs.String("base-url", "", "Override API base URL")
		timeout := fs.Duration("timeout", autotouch.DefaultTimeout, "HTTP request timeout")
		if err := fs.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		if fs.NArg() != 1 {
			fmt.Fprintln(stderr, "autotouch leads get: requires exactly one <lead_id> argument")
			return 2
		}

		client, err := newClient(*baseURL, *timeout)
		if err != nil {
			return printErr(stderr, err)
		}
		lead, err := client.Leads.Get(ctx, fs.Arg(0))
		if err != nil {
			return printErr(stderr, err)
		}
		return writeJSON(stdout, stderr, lead)

	default:
		fmt.Fprintf(stderr, "autotouch leads: unknown subcommand %q\n\n%s", args[0], usage)
		return 2
	}
}

func runCompanies(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	const usage = `Usage:
  autotouch companies query [--search TEXT] [--limit N] [--cursor CURSOR] [--qualified-only] [--sort FIELD] [--order asc|desc] [--base-url URL] [--timeout DURATION]
  autotouch companies get <company_id> [--base-url URL] [--timeout DURATION]

Manage and query companies through the Autotouch AI REST API.
`
	if len(args) == 0 || isHelpArg(args[0]) {
		fmt.Fprint(stdout, usage)
		return 0
	}

	switch args[0] {
	case "query":
		fs := flag.NewFlagSet("companies query", flag.ContinueOnError)
		fs.SetOutput(stderr)
		search := fs.String("search", "", "Free-text search query")
		limit := fs.Int("limit", 25, "Maximum number of companies to return")
		cursor := fs.String("cursor", "", "Pagination cursor from a previous query")
		qualifiedOnly := fs.Bool("qualified-only", false, "Return only qualified companies")
		sortField := fs.String("sort", "", "Field name to sort by")
		order := fs.String("order", "", "Sort direction (asc or desc)")
		baseURL := fs.String("base-url", "", "Override API base URL")
		timeout := fs.Duration("timeout", autotouch.DefaultTimeout, "HTTP request timeout")
		if err := fs.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		if fs.NArg() > 0 {
			fmt.Fprintf(stderr, "autotouch companies query: unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
			return 2
		}

		client, err := newClient(*baseURL, *timeout)
		if err != nil {
			return printErr(stderr, err)
		}
		resp, err := client.Companies.Query(ctx, &autotouch.QueryCompaniesRequest{
			Search:        *search,
			QualifiedOnly: *qualifiedOnly,
			Sort:          *sortField,
			Order:         *order,
			Limit:         *limit,
			Cursor:        *cursor,
		})
		if err != nil {
			return printErr(stderr, err)
		}
		return writeJSON(stdout, stderr, resp)

	case "get":
		fs := flag.NewFlagSet("companies get", flag.ContinueOnError)
		fs.SetOutput(stderr)
		baseURL := fs.String("base-url", "", "Override API base URL")
		timeout := fs.Duration("timeout", autotouch.DefaultTimeout, "HTTP request timeout")
		if err := fs.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		if fs.NArg() != 1 {
			fmt.Fprintln(stderr, "autotouch companies get: requires exactly one <company_id> argument")
			return 2
		}

		client, err := newClient(*baseURL, *timeout)
		if err != nil {
			return printErr(stderr, err)
		}
		company, err := client.Companies.Get(ctx, fs.Arg(0))
		if err != nil {
			return printErr(stderr, err)
		}
		return writeJSON(stdout, stderr, company)

	default:
		fmt.Fprintf(stderr, "autotouch companies: unknown subcommand %q\n\n%s", args[0], usage)
		return 2
	}
}

func newClient(baseURL string, timeout time.Duration) (*autotouch.Client, error) {
	opts := []autotouch.Option{
		autotouch.WithUserAgent("autotouch-cli-go/" + version),
	}
	if strings.TrimSpace(baseURL) != "" {
		opts = append(opts, autotouch.WithBaseURL(baseURL))
	}
	if timeout > 0 {
		opts = append(opts, autotouch.WithTimeout(timeout))
	}
	return autotouch.NewClientFromEnv(opts...)
}

func isHelpArg(arg string) bool {
	return arg == "-h" || arg == "--help" || arg == "help"
}

func writeJSON(stdout, stderr io.Writer, v any) int {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(stderr, "autotouch: encode output: %v\n", err)
		return 1
	}
	return 0
}

func printErr(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "error: %v\n", err)
	return 1
}
