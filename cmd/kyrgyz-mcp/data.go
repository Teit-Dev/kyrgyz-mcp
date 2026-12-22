package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"text/tabwriter"

	"github.com/Teit-Dev/kyrgyz-mcp/internal/data"
)

const dataUsage = `Optional data for the tools ky_analyze, ky_inflect, ky_spellcheck and ky_dictionary.
Their licenses differ from the license of the program, so they are installed separately.

Usage:
  kyrgyz-mcp data                               show the packages
  kyrgyz-mcp data install [-from path] [name…]  install the named packages, or all
  kyrgyz-mcp data remove name…                  remove packages

The folder is chosen by KYRGYZ_MCP_DATA. With -from the package is taken from a
zip file or from a folder with zip files instead of the internet. If
KYRGYZ_MCP_AUTO_DATA is "true", the server installs missing packages at start.
`

func runData(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	dir, err := data.DefaultDir()
	if err != nil {
		return err
	}
	store := &data.Store{Dir: dir}
	action := "list"
	if len(args) > 0 {
		action, args = args[0], args[1:]
	}
	switch action {
	case "list":
		w := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "PACKAGE\tINSTALLED\tLICENSE\tSOURCE\tFOR")
		for _, p := range data.Packages {
			installed := "no"
			if store.Installed(p) {
				installed = "yes"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", p.Name, installed, p.License, p.Source, p.About)
		}
		if err := w.Flush(); err != nil {
			return err
		}
		fmt.Fprintln(stdout, "\nFolder:", dir)
		return nil
	case "install":
		flags := flag.NewFlagSet("kyrgyz-mcp data install", flag.ContinueOnError)
		flags.SetOutput(stderr)
		from := flags.String("from", "", "zip file or folder to install from")
		if err := flags.Parse(args); err != nil {
			return err
		}
		packages, err := choose(flags.Args())
		if err != nil {
			return err
		}
		if len(packages) == 0 {
			packages = data.Packages
		}
		for _, p := range packages {
			if err := store.Install(ctx, p, *from); err != nil {
				return fmt.Errorf("%s: %w", p.Name, err)
			}
			fmt.Fprintf(stdout, "installed %s (%s, %s)\n", p.Name, p.Source, p.License)
		}
		return nil
	case "remove":
		packages, err := choose(args)
		if err != nil {
			return err
		}
		if len(packages) == 0 {
			return fmt.Errorf("name the packages to remove\n\n%s", dataUsage)
		}
		for _, p := range packages {
			if err := store.Remove(p); err != nil {
				return err
			}
			fmt.Fprintln(stdout, "removed", p.Name)
		}
		return nil
	case "help", "-h", "--help":
		fmt.Fprint(stdout, dataUsage)
		return nil
	}
	return fmt.Errorf("unknown action %q\n\n%s", action, dataUsage)
}

// installMissing downloads absent packages while the server is already running.
// Tools that need them work as soon as they are in place.
func installMissing(ctx context.Context, s *data.Store, log *slog.Logger) {
	for _, p := range data.Packages {
		if s.Installed(p) {
			continue
		}
		if err := s.Install(ctx, p, ""); err != nil {
			log.Warn("data package was not installed", "name", p.Name, "error", err)
			continue
		}
		log.Info("data package installed", "name", p.Name, "license", p.License)
	}
}

func choose(names []string) ([]data.Package, error) {
	var out []data.Package
	for _, n := range names {
		p, err := data.Find(n)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}
