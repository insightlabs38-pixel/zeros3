package main

import (
	"cmp"
	"slices"
	"testing"
	"unsafe"
)

// A metadata-only work measure: one parsed segment plus one scan iteration
// for each nested DEFLATE unit. RAW payload length is not charged as work
// because the verified in-memory parser advances by slicing, not copying.
// This is a deterministic operation-count model, not CPU or I/O prediction.
func adaptiveZIP1595(t *testing.T, label string, table []byte, segs []zipSeg, fixed *zipSparse1592) *zipSparse1592 {
	if len(segs) == 0 {
		t.Fatal("no verified segments")
	}
	var total int64
	for _, s := range segs {
		total += 1 + int64(len(s.units))
	}
	target := max(int64(64), (total+int64(len(fixed.heads))-1)/int64(len(fixed.heads)))
	z := &zipSparse1592{table: table, count: len(segs), heads: make([]zipRestartRow1592, 0, len(fixed.heads))}
	p := 0
	n, e := zipVar1592(table, &p)
	if e != nil || n != int64(len(segs)) {
		t.Fatal("exact verified count", e)
	}
	var out, plain, work int64
	for i, v := range segs {
		w := 1 + int64(len(v.units))
		if i == 0 || work > 0 && (work+w > target || i-int(z.heads[len(z.heads)-1].ordinal) >= 256) {
			z.heads = append(z.heads, zipRestartRow1592{int32(i), int32(p), out, plain})
			work = 0
		}
		s, e := zipScan1592(table, &p, out, plain)
		if e != nil || !same1592(s, v) {
			t.Fatal("exact adaptive projected segment", i, e)
		}
		out += s.outLen
		plain += s.plainLen
		work += w
	}
	if p != len(table) {
		t.Fatal("exact adaptive table consumption")
	}
	for _, arm := range []struct {
		name string
		d    *zipSparse1592
	}{{"fixed64", fixed}, {"adaptive", z}} {
		type sample struct{ work, bytes int64 }
		hist := make([]sample, 0, len(segs))
		var h int
		var scan, maxWork, maxRows int64
		var weighted float64
		for i, s := range segs {
			if h < len(arm.d.heads) && int(arm.d.heads[h].ordinal) == i {
				scan = 0
				h++
			}
			scan += 1 + int64(len(s.units))
			maxWork = max(maxWork, scan)
			maxRows = max(maxRows, int64(i)-int64(arm.d.heads[h-1].ordinal)+1)
			hist = append(hist, sample{scan, s.outLen})
			weighted += float64(scan) * float64(s.outLen)
		}
		slices.SortFunc(hist, func(a, b sample) int { return cmp.Compare(a.work, b.work) })
		var seen, p95 int64
		for _, x := range hist {
			seen += x.bytes
			if seen >= out-out/20 {
				p95 = x.work
				break
			}
		}
		t.Logf("zip1595 model label=%s arm=%s target=%d total_work=%d rows=%d directory_alloc=%d max_rows=%d max_work=%d byte_weighted_mean=%.2f byte_weighted_p95=%d", label, arm.name, target, total, len(arm.d.heads), int64(cap(arm.d.heads))*int64(unsafe.Sizeof(zipRestartRow1592{})), maxRows, maxWork, weighted/float64(out), p95)
	}
	return z
}
