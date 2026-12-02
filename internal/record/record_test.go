package record

import (
	"testing"

	"github.com/ot0m1/tsuriai/internal/config"
)

func TestKeyFuncNormalizesAcrossShapes(t *testing.T) {
	// A DB stores "Alice@Example.com"; the file system has /mail/example.com/alice.
	db, err := NewKeyFunc(config.Key{
		Columns:   []string{"address"},
		Transform: []config.Transform{{Trim: true}, {Lower: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	fs, err := NewKeyFunc(config.Key{
		Columns:   []string{"path"},
		Transform: []config.Transform{{Regex: `^/mail/([^/]+)/([^/]+)$`, Replace: "$2@$1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	k1, _ := db(Row{"address": " Alice@Example.com "})
	k2, _ := fs(Row{"path": "/mail/example.com/alice"})
	if k1 != "alice@example.com" || k1 != k2 {
		t.Errorf("db=%q fs=%q", k1, k2)
	}
}

func TestKeyFuncJoinsColumnsWithTab(t *testing.T) {
	kf, _ := NewKeyFunc(config.Key{Columns: []string{"user", "domain"}})
	got, _ := kf(Row{"user": "u1", "domain": "example.com"})
	if got != "u1\texample.com" {
		t.Errorf("got %q", got)
	}
}

func TestKeyFuncMissingColumn(t *testing.T) {
	kf, _ := NewKeyFunc(config.Key{Columns: []string{"nope"}})
	if _, err := kf(Row{"address": "a"}); err == nil {
		t.Error("want error for missing column")
	}
}

func TestBuildReportsDuplicates(t *testing.T) {
	kf, _ := NewKeyFunc(config.Key{Columns: []string{"k"}, Transform: []config.Transform{{Lower: true}}})
	s, err := Build([]Row{{"k": "A"}, {"k": "a"}, {"k": "a"}, {"k": "b"}}, kf)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Rows) != 2 || len(s.Dups) != 1 || s.Dups[0] != "a" {
		t.Errorf("rows=%d dups=%v", len(s.Rows), s.Dups)
	}
}
