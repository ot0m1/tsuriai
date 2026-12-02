package check

import (
	"sort"

	"github.com/ot0m1/tsuriai/internal/config"
	"github.com/ot0m1/tsuriai/internal/record"
)

// Kind tells which side a violation is on.
type Kind string

const (
	OnlyInA  Kind = "only_in_a"
	OnlyInB  Kind = "only_in_b"
	Mismatch Kind = "mismatch"
)

type Violation struct {
	Key  string `json:"key"`
	Kind Kind   `json:"kind"`
	A    string `json:"a,omitempty"`
	B    string `json:"b,omitempty"`
}

func Run(r config.Rule, a, b *record.Set) []Violation {
	var v []Violation
	switch r.Type {
	case "subset":
		v = diff(a, b, OnlyInA)
	case "equal":
		v = append(diff(a, b, OnlyInA), diff(b, a, OnlyInB)...)
	case "field":
		for k, ra := range a.Rows {
			rb, ok := b.Rows[k]
			if !ok {
				continue
			}
			if ra[r.FieldA] != rb[r.FieldB] {
				v = append(v, Violation{Key: k, Kind: Mismatch, A: ra[r.FieldA], B: rb[r.FieldB]})
			}
		}
	}
	sort.Slice(v, func(i, j int) bool {
		if v[i].Kind != v[j].Kind {
			return v[i].Kind < v[j].Kind
		}
		return v[i].Key < v[j].Key
	})
	return v
}

func diff(x, y *record.Set, kind Kind) []Violation {
	var v []Violation
	for k := range x.Rows {
		if _, ok := y.Rows[k]; !ok {
			v = append(v, Violation{Key: k, Kind: kind})
		}
	}
	return v
}

// Confirm keeps only violations present in both runs with the same kind.
// A key created or deleted between the two fetches disappears here.
func Confirm(first, second []Violation) []Violation {
	type id struct {
		k    string
		kind Kind
	}
	again := make(map[id]Violation, len(second))
	for _, s := range second {
		again[id{s.Key, s.Kind}] = s
	}
	var out []Violation
	for _, f := range first {
		if s, ok := again[id{f.Key, f.Kind}]; ok {
			out = append(out, s)
		}
	}
	return out
}
