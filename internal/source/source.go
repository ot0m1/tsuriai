package source

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/ot0m1/tsuriai/internal/config"
	"github.com/ot0m1/tsuriai/internal/record"
)

func Fetch(ctx context.Context, s config.Source) ([]record.Row, error) {
	switch s.Driver {
	case "mysql", "postgres":
		return fetchSQL(ctx, s)
	case "command":
		return fetchCommand(ctx, s)
	}
	return nil, fmt.Errorf("source %q: unknown driver %q", s.Name, s.Driver)
}

func fetchSQL(ctx context.Context, s config.Source) ([]record.Row, error) {
	dsn := os.Getenv(s.DSNEnv)
	if dsn == "" {
		return nil, fmt.Errorf("source %q: %s is empty", s.Name, s.DSNEnv)
	}
	driver := s.Driver
	if driver == "postgres" {
		driver = "pgx"
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.Name, err)
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx, s.Query)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.Name, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var out []record.Row
	vals := make([]sql.NullString, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return nil, fmt.Errorf("source %q: %w", s.Name, err)
		}
		r := make(record.Row, len(cols))
		for i, c := range cols {
			r[c] = vals[i].String
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("source %q: %w", s.Name, err)
	}
	return out, nil
}

func fetchCommand(ctx context.Context, s config.Source) ([]record.Row, error) {
	cmd := exec.CommandContext(ctx, s.Command[0], s.Command[1:]...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("source %q: %w: %s", s.Name, err, strings.TrimSpace(stderr.String()))
	}
	var out []record.Row
	sc := bufio.NewScanner(bytes.NewReader(stdout))
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != len(s.Columns) {
			return nil, fmt.Errorf("source %q: line has %d fields, want %d: %q", s.Name, len(f), len(s.Columns), line)
		}
		r := make(record.Row, len(f))
		for i, c := range s.Columns {
			r[c] = f[i]
		}
		out = append(out, r)
	}
	return out, sc.Err()
}
