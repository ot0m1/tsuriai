package check

import (
	"reflect"
	"testing"

	"github.com/ot0m1/tsuriai/internal/config"
	"github.com/ot0m1/tsuriai/internal/record"
)

func set(rows map[string]record.Row) *record.Set { return &record.Set{Rows: rows} }

func TestRun(t *testing.T) {
	a := set(map[string]record.Row{
		"alice@example.com": {"plan": "pro"},
		"bob@example.com":   {"plan": "free"},
		"carol@example.com": {"plan": "free"},
	})
	b := set(map[string]record.Row{
		"alice@example.com": {"plan_name": "pro"},
		"bob@example.com":   {"plan_name": "pro"},
		"dave@example.com":  {"plan_name": "free"},
	})

	tests := []struct {
		name string
		rule config.Rule
		want []Violation
	}{
		{
			name: "subset reports keys only in a",
			rule: config.Rule{Type: "subset"},
			want: []Violation{{Key: "carol@example.com", Kind: OnlyInA}},
		},
		{
			name: "equal reports both directions",
			rule: config.Rule{Type: "equal"},
			want: []Violation{
				{Key: "carol@example.com", Kind: OnlyInA},
				{Key: "dave@example.com", Kind: OnlyInB},
			},
		},
		{
			name: "field compares only keys present on both sides",
			rule: config.Rule{Type: "field", FieldA: "plan", FieldB: "plan_name"},
			want: []Violation{{Key: "bob@example.com", Kind: Mismatch, A: "free", B: "pro"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Run(tt.rule, a, b); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestConfirmDropsKeysThatChangedBetweenFetches(t *testing.T) {
	first := []Violation{
		{Key: "stale", Kind: OnlyInA},
		{Key: "being-created", Kind: OnlyInA},
		{Key: "flipped", Kind: OnlyInB},
	}
	second := []Violation{
		{Key: "stale", Kind: OnlyInA},
		{Key: "flipped", Kind: OnlyInA},
	}
	want := []Violation{{Key: "stale", Kind: OnlyInA}}
	if got := Confirm(first, second); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
