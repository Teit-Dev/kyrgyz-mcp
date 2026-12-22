// Command kyrgyz-mcp is an MCP server with tools for the Kyrgyz language.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/Teit-Dev/kyrgyz-mcp/internal/data"
	"github.com/Teit-Dev/kyrgyz-mcp/internal/server"
)

// version is set by the release build.
var version = ""

const usage = `kyrgyz-mcp: Kyrgyz language tools for MCP clients

Usage:
  kyrgyz-mcp [stdio] [flags]   serve one local client over stdin/stdout (default)
  kyrgyz-mcp serve [flags]     serve over Streamable HTTP at /mcp
  kyrgyz-mcp data              show, install or remove the optional data packages
  kyrgyz-mcp version

Run "kyrgyz-mcp stdio -h" or "kyrgyz-mcp serve -h" for flags.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "kyrgyz-mcp:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	command := "stdio"
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		command, args = args[0], args[1:]
	} else if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		command = "help"
	} else if len(args) > 0 && (args[0] == "-version" || args[0] == "--version") {
		command = "version"
	}

	flags := flag.NewFlagSet("kyrgyz-mcp "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	maxChars := flags.Int("max-chars", server.DefaultMaxChars, "maximum length of an input text, in characters")
	verbose := flags.Bool("verbose", false, "log each tool call to stderr: name, length and time, never the text")

	switch command {
	case "stdio", "serve":
	case "data":
		return runData(ctx, args, stdout, stderr)
	case "version":
		fmt.Fprintln(stdout, buildVersion())
		return nil
	case "help":
		fmt.Fprint(stdout, usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n\n%s", command, usage)
	}

	addr, perMinute := "", 0
	if command == "serve" {
		flags.StringVar(&addr, "addr", "127.0.0.1:8080", "address to listen on")
		flags.IntVar(&perMinute, "rate", 120, "requests per minute from one IP address, 0 for no limit")
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if *maxChars <= 0 || perMinute < 0 {
		return errors.New("-max-chars must be positive and -rate must not be negative")
	}

	log := slog.New(slog.NewTextHandler(stderr, nil))
	dir, err := data.DefaultDir()
	if err != nil {
		log.Warn("only the tools that need no data will work", "error", err)
	}
	cfg := server.Config{Version: buildVersion(), MaxChars: *maxChars, Data: &data.Store{Dir: dir}}
	if *verbose {
		cfg.Logger = log
	}
	s := server.New(cfg)
	if auto := os.Getenv("KYRGYZ_MCP_AUTO_DATA"); dir != "" && (auto == "true" || auto == "1") {
		cfg.Data.AutoInstall(ctx, log)
	}
	if command == "stdio" {
		err := s.Run(ctx, stdio(os.Stdin, os.Stdout))
		if ctx.Err() != nil {
			return nil
		}
		return err
	}

	token := os.Getenv("KYRGYZ_MCP_TOKEN")
	return serve(ctx, addr, server.Handler(s, server.HTTPConfig{Token: token, PerMinute: perMinute}), token != "", log)
}

func serve(ctx context.Context, addr string, h http.Handler, hasToken bool, log *slog.Logger) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	if a, ok := l.Addr().(*net.TCPAddr); ok && !a.IP.IsLoopback() && !hasToken {
		log.Warn("other computers can reach this address and no token is set; set KYRGYZ_MCP_TOKEN")
	}
	srv := &http.Server{
		Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute,
		WriteTimeout: time.Minute, // answers are short; there are no streams
	}
	log.Info("listening", "url", "http://"+l.Addr().String()+"/mcp")
	done := make(chan error, 1)
	go func() { done <- srv.Serve(l) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		end, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(end)
	}
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if i, ok := debug.ReadBuildInfo(); ok && i.Main.Version != "" && i.Main.Version != "(devel)" {
		return i.Main.Version
	}
	return "dev"
}
