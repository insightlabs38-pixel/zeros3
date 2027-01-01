package main

import (
	"context"
	"slices"
	"strings"
)

// scan is the exact answer (section 16zz10).
func (a *vqAt) scan(ctx context.Context, where *QueryExpr, asks [][]byte, k int, n *int64) ([][]VectorCandidate, error) {
	x := &VectorSearch{Field: a.field.Name, Metric: a.metric, Queries: asks, K: k}
	if where != nil {
		set, err := a.selected(ctx, where)
		if err != nil {
			return nil, err
		}
		x.Only = set
	}
	out, st, err := a.t.Nearest(ctx, x)
	*n += st.Vectors * int64(len(asks))
	return out, err
}

// selected gives the tuples of the rows that an expression selects, ascending.
func (a *vqAt) selected(ctx context.Context, where *QueryExpr) ([]string, error) {
	out := []string{}
	_, err := a.s.RecordsQuery(ctx, &RecordsQuery{Version: tqVersion, From: a.at, Select: []string{a.t.schema.Fields[a.t.schema.key[0]].Name}, Where: where}, func(_ *QueryResult, r *QueryRow) (bool, error) {
		out = append(out, strings.TrimPrefix(r.key, typedPartRow))
		return false, nil
	})
	slices.Sort(out)
	return out, err
}

func (a *vqAt) allowed(ctx context.Context, where *QueryExpr) (map[string]bool, error) {
	l, err := a.selected(ctx, where)
	out := map[string]bool{}
	for _, x := range l {
		out[x] = true
	}
	return out, err
}

var vqIndexHook func(a *vqAt, q *VectorQuery) ([]vqIndex, []string, error)

func (s *Store) vqIndexes(a *vqAt, q *VectorQuery) ([]vqIndex, []string, error) {
	if vqIndexHook != nil {
		return vqIndexHook(a, q)
	}
	return nil, []string{"there is no vector index"}, nil
}
