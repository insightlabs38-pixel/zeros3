package main

import (
	"cmp"
	"slices"
	"sort"
	"testing"
)

func groupKey117(s *repCLSlot) uint64 {
	flag := uint64(0)
	if s.Sp == repCLSpBlob && s.Stream >= repCLStG1 {
		flag = 1
	}
	return uint64(s.Sp)<<24 | uint64(s.Set)<<16 | uint64(uint8(s.Self+1))<<8 | flag
}

func skip117(s *repCLSlot) bool {
	if s.Sp == repCLSpLayout {
		return true
	}
	if s.Sp == repCLSpRow && s.Self >= 0 {
		t, r, ok := repCLRowOf(s.Set, s.Val)
		return ok && t == int(s.Self) && r > 0
	}
	return false
}
func group117(slots []repCLSlot, mode string) []uint32 {
	if mode == "linear" {
		count := make(map[uint64]int, 32)
		ord := make([]uint64, 0, 32)
		n := 0
		for i := range slots {
			s := &slots[i]
			if skip117(s) {
				continue
			}
			k := groupKey117(s)
			if count[k] == 0 {
				ord = append(ord, k)
			}
			count[k]++
			n++
		}
		slices.Sort(ord)
		off := 0
		for _, k := range ord {
			n := count[k]
			count[k] = off
			off += n
		}
		out := make([]uint32, n)
		for i := range slots {
			s := &slots[i]
			if skip117(s) {
				continue
			}
			k := groupKey117(s)
			pos := count[k]
			out[pos] = uint32(i)
			count[k] = pos + 1
		}
		return out
	}
	out := make([]uint32, 0, len(slots))
	for i := range slots {
		if !skip117(&slots[i]) {
			out = append(out, uint32(i))
		}
	}
	if mode == "stock" {
		sort.Slice(out, func(i, j int) bool { return groupKey117(&slots[out[i]]) < groupKey117(&slots[out[j]]) })
	} else {
		slices.SortFunc(out, func(i, j uint32) int { return cmp.Compare(groupKey117(&slots[i]), groupKey117(&slots[j])) })
	}
	return out
}

func tableGroup117(t testing.TB, s asset116) []repCLSlot {
	n, e := repCLtableSlotCount(s.f)
	if e != nil {
		t.Fatal(e)
	}
	q, e := repCLcompactTableSlots(s.f, s.buf, make([]repCLSlot, 0, n))
	if e != nil {
		t.Fatal(e)
	}
	return q
}

var holdGroup117 []uint32

func BenchmarkMA117Group(b *testing.B) {
	for _, s := range assets116(b) {
		q := tableGroup117(b, s)
		ctrl := group117(q, "stock")
		for _, m := range []string{"stock", "typed", "linear"} {
			actual := group117(q, m)
			if len(actual) != len(ctrl) {
				b.Fatal("length", s.name, m)
			}
			for j, i := range actual {
				if groupKey117(&q[i]) != groupKey117(&q[ctrl[j]]) {
					b.Fatal("group geometry", s.name, m, j)
				}
			}
			a, b0 := slices.Clone(actual), slices.Clone(ctrl)
			slices.Sort(a)
			slices.Sort(b0)
			if !slices.Equal(a, b0) {
				b.Fatal("changed candidate set")
			}
			b.Run(s.name+"/"+m, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					holdGroup117 = group117(q, m)
				}
			})
		}
	}
}
