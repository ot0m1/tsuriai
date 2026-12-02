package config

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Sources []Source `yaml:"sources"`
	Rules   []Rule   `yaml:"rules"`
	// Recheck is the wait before re-fetching sources for keys that disagreed.
	// Only keys that disagree on both fetches are reported.
	Recheck Duration `yaml:"recheck"`
}

type Source struct {
	Name string `yaml:"name"`
	// Driver is "mysql", "postgres" or "command".
	Driver string `yaml:"driver"`
	// DSNEnv names the environment variable holding the DSN (SQL drivers only).
	DSNEnv string `yaml:"dsn_env"`
	Query  string `yaml:"query"`
	// Command is run without a shell. Each output line is one record,
	// split by tab into Columns.
	Command []string `yaml:"command"`
	Columns []string `yaml:"columns"`
	Key     Key      `yaml:"key"`
}

type Key struct {
	Columns   []string    `yaml:"columns"`
	Transform []Transform `yaml:"transform"`
}

type Transform struct {
	Lower   bool   `yaml:"lower"`
	Upper   bool   `yaml:"upper"`
	Trim    bool   `yaml:"trim"`
	Regex   string `yaml:"regex"`
	Replace string `yaml:"replace"`
}

type Rule struct {
	Name string `yaml:"name"`
	// Type is "subset", "equal" or "field".
	Type string `yaml:"type"`
	A    string `yaml:"a"`
	B    string `yaml:"b"`
	// Field compares column FieldA in A with FieldB in B (type "field" only).
	FieldA string `yaml:"field_a"`
	FieldB string `yaml:"field_b"`
}

type Duration struct{ time.Duration }

func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	v, err := time.ParseDuration(n.Value)
	if err != nil {
		return fmt.Errorf("recheck: %w", err)
	}
	d.Duration = v
	return nil
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

func (c *Config) Validate() error {
	names := map[string]bool{}
	for _, s := range c.Sources {
		if s.Name == "" {
			return fmt.Errorf("source without name")
		}
		if names[s.Name] {
			return fmt.Errorf("duplicate source %q", s.Name)
		}
		names[s.Name] = true
		switch s.Driver {
		case "mysql", "postgres":
			if s.DSNEnv == "" || s.Query == "" {
				return fmt.Errorf("source %q: dsn_env and query are required", s.Name)
			}
		case "command":
			if len(s.Command) == 0 || len(s.Columns) == 0 {
				return fmt.Errorf("source %q: command and columns are required", s.Name)
			}
		default:
			return fmt.Errorf("source %q: unknown driver %q", s.Name, s.Driver)
		}
		if len(s.Key.Columns) == 0 {
			return fmt.Errorf("source %q: key.columns is required", s.Name)
		}
	}
	if len(c.Rules) == 0 {
		return fmt.Errorf("no rules")
	}
	for _, r := range c.Rules {
		if r.Name == "" {
			return fmt.Errorf("rule without name")
		}
		if !names[r.A] || !names[r.B] {
			return fmt.Errorf("rule %q: unknown source in a/b", r.Name)
		}
		switch r.Type {
		case "subset", "equal":
		case "field":
			if r.FieldA == "" || r.FieldB == "" {
				return fmt.Errorf("rule %q: field_a and field_b are required", r.Name)
			}
		default:
			return fmt.Errorf("rule %q: unknown type %q", r.Name, r.Type)
		}
	}
	return nil
}
