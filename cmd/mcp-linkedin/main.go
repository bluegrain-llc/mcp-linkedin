package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"

	linkedin "github.com/bluegrain-llc/mcp-linkedin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/term"
)

func printJSON(value any) { _ = json.NewEncoder(os.Stdout).Encode(value) }
func flags(name string) *flag.FlagSet {
	f := flag.NewFlagSet(name, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	return f
}
func parse(f *flag.FlagSet, args []string) error {
	if f.Parse(args) != nil || len(f.Args()) != 0 {
		return errors.New("invalid command flags; run mcp-linkedin help")
	}
	return nil
}
func credentials() (linkedin.Credentials, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return linkedin.Credentials{}, errors.New("native login requires a local interactive terminal; credentials are never accepted in CLI arguments or MCP parameters")
	}
	read := func(prompt string) (string, error) {
		fmt.Fprint(os.Stderr, prompt)
		data, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", errors.New("could not read hidden local input")
		}
		value := string(data)
		for i := range data {
			data[i] = 0
		}
		return value, nil
	}
	username, err := read("LinkedIn email or phone (hidden): ")
	if err != nil {
		return linkedin.Credentials{}, err
	}
	password, err := read("LinkedIn password (hidden): ")
	if err != nil {
		return linkedin.Credentials{}, err
	}
	return linkedin.NewCredentials(username, password)
}
func run(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Println(`mcp-linkedin [--config-dir PATH] COMMAND

serve [--enable-writes]                       Serve MCP over stdio
auth login --account ALIAS [--replace] [--device JSON]
auth stage --account ALIAS                    Stage one private native login
auth verify --account ALIAS                   Verify a saved session
auth list                                    List local account aliases
auth remove --account ALIAS                   Remove local account credentials
skills [--directory PATH]                     Install bundled agent skills
catalog [--kind operations|routes|protocol]   Print extracted client contracts
version                                      Print binary version

Login prompts run locally with hidden input. No browser is used.`)
		return nil
	}
	global := flags("mcp-linkedin")
	config := global.String("config-dir", "", "private account directory")
	if global.Parse(args) != nil {
		return errors.New("invalid global flags")
	}
	args = global.Args()
	if len(args) == 0 {
		return errors.New("missing command")
	}
	store, err := linkedin.NewStore(*config)
	if err != nil {
		return err
	}
	switch args[0] {
	case "version":
		if len(args) != 1 {
			return errors.New("unexpected version arguments")
		}
		fmt.Println(linkedin.Version)
		return nil
	case "serve":
		f := flags("serve")
		writes := f.Bool("enable-writes", false, "")
		if err = parse(f, args[1:]); err != nil {
			return err
		}
		return linkedin.NewServer(store, *writes).Run(ctx, &mcp.StdioTransport{})
	case "catalog":
		f := flags("catalog")
		kind := f.String("kind", "operations", "")
		if err = parse(f, args[1:]); err != nil {
			return err
		}
		switch *kind {
		case "operations":
			printJSON(linkedin.Operations())
		case "routes":
			printJSON(linkedin.Routes())
		case "protocol":
			printJSON(linkedin.Protocol())
		default:
			return errors.New("unknown catalog kind")
		}
		return nil
	case "skills":
		home, err := os.UserHomeDir()
		if err != nil {
			return errors.New("cannot determine skill destination")
		}
		base := os.Getenv("CODEX_HOME")
		if base == "" {
			base = filepath.Join(home, ".codex")
		}
		f := flags("skills")
		directory := f.String("directory", filepath.Join(base, "skills"), "")
		if err = parse(f, args[1:]); err != nil {
			return err
		}
		installed, err := linkedin.InstallSkills(*directory)
		if err != nil {
			return err
		}
		printJSON(linkedin.Object{"installed": installed, "directory": *directory})
		return nil
	case "auth":
		if len(args) < 2 {
			return errors.New("missing auth subcommand")
		}
		f := flags("auth")
		account := f.String("account", "", "")
		replace := f.Bool("replace", false, "")
		devicePath := f.String("device", "", "")
		if err = parse(f, args[2:]); err != nil {
			return err
		}
		if args[1] != "login" && (*replace || *devicePath != "") {
			return errors.New("--replace and --device apply only to auth login")
		}
		switch args[1] {
		case "list":
			if *account != "" || *replace || *devicePath != "" {
				return errors.New("unexpected auth list flags")
			}
			accounts, e := store.Accounts()
			if e != nil {
				return e
			}
			printJSON(linkedin.Object{"accounts": accounts})
		case "remove":
			if e := store.Remove(*account); e != nil {
				return e
			}
			printJSON(linkedin.Object{"account": *account, "local_credentials_removed": true})
		case "verify":
			session, e := store.Load(*account)
			if e != nil {
				return e
			}
			client, e := linkedin.NewClient(session, nil)
			if e != nil {
				return e
			}
			defer client.Close()
			if _, e = client.Me(ctx); e != nil {
				return e
			}
			printJSON(linkedin.Object{"account": *account, "authenticated_read": "passed", "route": "me"})
		case "stage", "login":
			exists, e := store.Exists(*account)
			if e != nil {
				return e
			}
			if args[1] == "login" && exists && !*replace {
				return errors.New("account already connected; use --replace to reconnect")
			}
			var device *linkedin.Device
			if *devicePath != "" {
				data, e := os.ReadFile(*devicePath)
				if e != nil || len(data) > 16384 {
					return errors.New("could not read bounded Android profile JSON")
				}
				var d linkedin.Device
				if json.Unmarshal(data, &d) != nil {
					return errors.New("invalid Android profile JSON")
				}
				if e = d.Validate(); e != nil {
					return e
				}
				device = &d
			}
			secret, e := credentials()
			if e != nil {
				return e
			}
			if args[1] == "stage" {
				if e = store.Stage(*account, secret); e != nil {
					return e
				}
				printJSON(linkedin.Object{"account": *account, "staged": true, "expires_in_seconds": 900, "next_tool": "connect_account"})
			} else {
				result, e := store.Login(ctx, *account, secret, *replace, device, nil)
				if e != nil {
					return e
				}
				printJSON(result)
			}
		default:
			return errors.New("unknown auth subcommand")
		}
		return nil
	default:
		return errors.New("unknown command; run mcp-linkedin help")
	}
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := run(ctx, os.Args[1:]); err != nil {
		_ = json.NewEncoder(os.Stderr).Encode(map[string]string{"error": err.Error()})
		os.Exit(1)
	}
}
