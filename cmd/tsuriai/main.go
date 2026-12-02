package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/ot0m1/tsuriai/internal/check"
	"github.com/ot0m1/tsuriai/internal/config"
	"github.com/ot0m1/tsuriai/internal/record"
	"github.com/ot0m1/tsuriai/internal/source"
)

var version = "dev"

type result struct {
	Rule       string            `json:"rule"`
	Type       string            `json:"type"`
	A          string            `json:"a"`
	B          string            `json:"b"`
	Violations []check.Violation `json:"violations"`
}

func main() {
	os.Exit(run())
}

func run() int {
	cfgPath := flag.String("c", "tsuriai.yaml", "config file")
	format := flag.String("format", "text", "output format: text or json")
	showVersion := flag.Bool("version", false, "print version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return 0
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tsuriai:", err)
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	results, err := evaluate(ctx, cfg, cfg.Rules)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tsuriai:", err)
		return 2
	}

	if cfg.Recheck.Duration > 0 && total(results) > 0 {
		select {
		case <-time.After(cfg.Recheck.Duration):
		case <-ctx.Done():
			return 2
		}
		var again []config.Rule
		for i, r := range cfg.Rules {
			if len(results[i].Violations) > 0 {
				again = append(again, r)
			}
		}
		second, err := evaluate(ctx, cfg, again)
		if err != nil {
			fmt.Fprintln(os.Stderr, "tsuriai:", err)
			return 2
		}
		byRule := map[string][]check.Violation{}
		for _, s := range second {
			byRule[s.Rule] = s.Violations
		}
		for i := range results {
			if len(results[i].Violations) > 0 {
				results[i].Violations = check.Confirm(results[i].Violations, byRule[results[i].Rule])
			}
		}
	}

	if *format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(results); err != nil {
			fmt.Fprintln(os.Stderr, "tsuriai:", err)
			return 2
		}
	} else {
		printText(os.Stdout, results)
	}
	if total(results) > 0 {
		return 1
	}
	return 0
}

// evaluate fetches each source used by rules once and runs the rules.
func evaluate(ctx context.Context, cfg *config.Config, rules []config.Rule) ([]result, error) {
	sets := map[string]*record.Set{}
	load := func(name string) (*record.Set, error) {
		if s, ok := sets[name]; ok {
			return s, nil
		}
		for _, src := range cfg.Sources {
			if src.Name != name {
				continue
			}
			rows, err := source.Fetch(ctx, src)
			if err != nil {
				return nil, err
			}
			kf, err := record.NewKeyFunc(src.Key)
			if err != nil {
				return nil, fmt.Errorf("source %q: %w", name, err)
			}
			set, err := record.Build(rows, kf)
			if err != nil {
				return nil, fmt.Errorf("source %q: %w", name, err)
			}
			if len(set.Dups) > 0 {
				fmt.Fprintf(os.Stderr, "tsuriai: source %q: %d duplicate keys (last row wins), e.g. %q\n", name, len(set.Dups), set.Dups[0])
			}
			sets[name] = set
			return set, nil
		}
		return nil, fmt.Errorf("unknown source %q", name)
	}

	out := make([]result, 0, len(rules))
	for _, r := range rules {
		a, err := load(r.A)
		if err != nil {
			return nil, err
		}
		b, err := load(r.B)
		if err != nil {
			return nil, err
		}
		out = append(out, result{Rule: r.Name, Type: r.Type, A: r.A, B: r.B, Violations: check.Run(r, a, b)})
	}
	return out, nil
}

func total(rs []result) int {
	n := 0
	for _, r := range rs {
		n += len(r.Violations)
	}
	return n
}

func printText(w io.Writer, rs []result) {
	for _, r := range rs {
		fmt.Fprintf(w, "%s (%s %s %s): %d\n", r.Rule, r.Type, r.A, r.B, len(r.Violations))
		for _, v := range r.Violations {
			switch v.Kind {
			case check.OnlyInA:
				fmt.Fprintf(w, "  only in %s: %s\n", r.A, v.Key)
			case check.OnlyInB:
				fmt.Fprintf(w, "  only in %s: %s\n", r.B, v.Key)
			case check.Mismatch:
				fmt.Fprintf(w, "  mismatch: %s (%s=%q %s=%q)\n", v.Key, r.A, v.A, r.B, v.B)
			}
		}
	}
}
