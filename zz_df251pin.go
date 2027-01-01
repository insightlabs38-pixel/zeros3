package main

import (
	"context"
	"encoding/binary"
	"math"
	"strings"
)

// Adapters over the pin; they go when DF248-DF250 are merged.

func vqFloats(v *TypedValue) ([]float32, error) {
	if len(v.B)%4 != 0 {
		return nil, vlErr("no vector")
	}
	out := make([]float32, len(v.B)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(v.B[4*i:]))
	}
	return out, nil
}

func vqDistance(metric string, a, b []float32) float64 {
	var dot, aa, bb, dd float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		aa += x * x
		bb += y * y
		dd += (x - y) * (x - y)
	}
	switch metric {
	case "ip":
		return -dot
	case "cosine":
		if aa == 0 || bb == 0 {
			return 1
		}
		return 1 - dot/math.Sqrt(aa*bb)
	}
	return dd
}

func (a *vqAt) rows(ctx context.Context, where *QueryExpr, sel string, fn func(tuple string, v *TypedValue) error) error {
	_, err := a.s.RecordsQuery(ctx, &RecordsQuery{Version: tqVersion, From: a.at, Select: []string{sel}, Where: where}, func(_ *QueryResult, r *QueryRow) (bool, error) {
		return false, fn(strings.Clone(r.key[1:]), &r.vals[0])
	})
	return err
}

func (a *vqAt) scan(ctx context.Context, field string, where *QueryExpr, asks [][]float32, k int, n *int64) ([][]vqHit, error) {
	top := make([]vqTop, len(asks))
	err := a.rows(ctx, where, field, func(tuple string, v *TypedValue) error {
		if v.State == TypedUnread {
			c, err := a.t.pick([]string{field}, false)
			if err != nil {
				return err
			}
			if err := c.fetch(a.t.schema.Fields[a.field].ID, tuple, v); err != nil {
				return err
			}
		}
		if v.State != TypedPresent {
			return nil
		}
		f, err := vqFloats(v)
		if err != nil {
			return err
		}
		if len(f) != a.dim {
			return vlErr("the question has dimension %d, a row %d", a.dim, len(f))
		}
		for i := range asks {
			top[i].k = k
			top[i].add(vqHit{tuple, vqDistance(a.metric, asks[i], f)})
			*n++
		}
		return nil
	})
	out := make([][]vqHit, len(asks))
	for i := range top {
		out[i] = top[i].sorted()
	}
	return out, err
}

func (a *vqAt) allowed(ctx context.Context, where *QueryExpr) (map[string]bool, error) {
	out := map[string]bool{}
	return out, a.rows(ctx, where, a.t.schema.Fields[a.t.schema.key[0]].Name, func(tuple string, _ *TypedValue) error {
		out[tuple] = true
		return nil
	})
}

var vqIndexHook func(a *vqAt, q *VectorQuery) ([]vqIndex, []string, error)

func (s *Store) vqIndexes(a *vqAt, q *VectorQuery) ([]vqIndex, []string, error) {
	if vqIndexHook != nil {
		return vqIndexHook(a, q)
	}
	return nil, []string{"there is no vector index"}, nil
}
