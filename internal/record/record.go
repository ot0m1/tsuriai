package record

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ot0m1/tsuriai/internal/config"
)

// Row is one record from a source, keyed by column name.
type Row map[string]string

// Set maps a normalized key to its row.
type Set struct {
	Rows map[string]Row
	// Dups lists keys that appeared more than once in the source.
	Dups []string
}

type KeyFunc func(Row) (string, error)

func NewKeyFunc(k config.Key) (KeyFunc, error) {
	type step func(string) string
	var steps []step
	for _, t := range k.Transform {
		switch {
		case t.Lower:
			steps = append(steps, strings.ToLower)
		case t.Upper:
			steps = append(steps, strings.ToUpper)
		case t.Trim:
			steps = append(steps, strings.TrimSpace)
		case t.Regex != "":
			re, err := regexp.Compile(t.Regex)
			if err != nil {
				return nil, fmt.Errorf("key transform: %w", err)
			}
			repl := t.Replace
			steps = append(steps, func(s string) string { return re.ReplaceAllString(s, repl) })
		default:
			return nil, fmt.Errorf("key transform: empty step")
		}
	}
	cols := k.Columns
	return func(r Row) (string, error) {
		parts := make([]string, len(cols))
		for i, c := range cols {
			v, ok := r[c]
			if !ok {
				return "", fmt.Errorf("key column %q not in row", c)
			}
			parts[i] = v
		}
		s := strings.Join(parts, "\t")
		for _, f := range steps {
			s = f(s)
		}
		return s, nil
	}, nil
}

func Build(rows []Row, kf KeyFunc) (*Set, error) {
	s := &Set{Rows: make(map[string]Row, len(rows))}
	seen := map[string]bool{}
	for _, r := range rows {
		k, err := kf(r)
		if err != nil {
			return nil, err
		}
		if _, ok := s.Rows[k]; ok && !seen[k] {
			s.Dups = append(s.Dups, k)
			seen[k] = true
		}
		s.Rows[k] = r
	}
	return s, nil
}
