package main

import (
	"slices"
	"testing"
)

type tableSpan117 struct{ lo, hi int }

func tableBounds117(all []repCLSlot) ([repCLNumTables]tableSpan117, bool) {
	var span [repCLNumTables]tableSpan117
	for i := 0; i < len(all); {
		t := int(all[i].Table)
		if t >= len(span) || span[t].hi != 0 {
			return span, false
		}
		end := i + 1
		for end < len(all) && all[end].Table == all[i].Table {
			end++
		}
		span[t] = tableSpan117{i, end}
		i = end
	}
	return span, true
}
func compareTableWalk117(t *testing.T, name string, all []repCLSlot) {
	t.Helper()
	sp, flat := tableBounds117(all)
	nBase, nFast, calls := 0, 0, 0
	for _, stage := range []struct {
		stream uint8
		tables []int
	}{{repCLStG0a, repCLstageG0a}, {repCLStG0b, repCLstageG0b}, {repCLStG2, repCLstageG2}} {
		for _, k := range stage.tables {
			var broad, local []int64
			nBase += len(all)
			for _, s := range all {
				if int(s.Table) == k && s.Stream == stage.stream && s.Sp != repCLSpLayout {
					broad = append(broad, s.Off)
				}
			}
			a := all
			if flat {
				a = all[sp[k].lo:sp[k].hi]
			}
			nFast += len(a)
			for _, s := range a {
				if int(s.Table) == k && s.Stream == stage.stream && s.Sp != repCLSpLayout {
					local = append(local, s.Off)
				}
			}
			if !slices.Equal(local, broad) {
				t.Fatal(name, k, stage.stream)
			}
			calls += len(local)
		}
	}
	t.Logf("visits117\t%s\t%d\t%d\t%d\t%d\t%v", name, len(all), nBase, nFast, calls, flat)
}
func TestMA117SlotVisits(t *testing.T) {
	for _, x := range assets116(t) {
		n, e := repCLtableSlotCount(x.f)
		if e != nil {
			t.Fatal(x.name, e)
		}
		all, e := repCLcompactTableSlots(x.f, x.buf, make([]repCLSlot, 0, n))
		if e != nil {
			t.Fatal(x.name, e)
		}
		compareTableWalk117(t, x.name, all)
		if len(all) > 30 {
			q := slices.Clone(all)
			i := len(q) / 2
			q[0], q[i] = q[i], q[0]
			compareTableWalk117(t, x.name+"/interleaved", q)
		}
	}
}
