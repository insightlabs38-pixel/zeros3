package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"
)

type ma3239Identity struct{ key, id, stamp string }
type ma3239Delta struct {
	row  ma3239Identity
	live bool
}
type ma3239View struct {
	s     *Store
	base  *ma3230Arena
	delta [32]ma3239Delta
	n     int
	rev   uint64
	busy  bool
	after func()
}
type ma3239Page struct {
	rows            []uploadXML
	nextKey, nextID string
	truncated       bool
}

func ma3239Cmp(a, b ma3239Identity) int {
	if c := cmp.Compare(a.key, b.key); c != 0 {
		return c
	}
	return cmp.Compare(a.id, b.id)
}
func ma3239Row(a *ma3230Arena, i int) ma3239Identity {
	r := a.rows[i]
	var begin uint32
	if i > 0 {
		begin = a.rows[i-1].stampEnd
	}
	return ma3239Identity{a.keys[r.start:r.middle], a.keys[r.middle:r.end], a.times[begin:r.stampEnd]}
}
func (v *ma3239View) change(u *multipartUpload, live bool) {
	v.s.mu.Lock()
	defer v.s.mu.Unlock()
	if live {
		v.s.uploads[u.uploadID] = u
	} else {
		delete(v.s.uploads, u.uploadID)
	}
	if u.bucket != "b" {
		return
	}
	v.rev++
	if v.base == nil {
		return
	}
	var slot int
	for slot = 0; slot < v.n; slot++ {
		if v.delta[slot].row.id == u.uploadID {
			break
		}
	}
	if slot == len(v.delta) || len(u.key) > 1024 || len(u.uploadID) > 128 {
		v.base = nil
		clear(v.delta[:])
		v.n = 0
		return
	}
	row := ma3239Identity{strings.Clone(u.key), strings.Clone(u.uploadID), iso8601(u.createdAt)}
	v.delta[slot] = ma3239Delta{row, live}
	if slot == v.n {
		v.n++
	}
}
func ma3239Live(s *Store, key, id string, lim int) (ma3239Page, error) {
	p, e := s.ListMultipartUploads("b", "", "", key, id, lim)
	if e != nil {
		return ma3239Page{}, e
	}
	out := ma3239Page{make([]uploadXML, 0, len(p.uploads)), p.nextKeyMarker, p.nextUploadIDMarker, p.truncated}
	for _, r := range p.uploads {
		out.rows = append(out.rows, uploadXML{Key: r.key, UploadId: r.uploadID, Initiated: iso8601(r.createdAt)})
	}
	return out, nil
}
func (v *ma3239View) page(key, id string, lim int) (ma3239Page, error) {
	if lim <= 0 {
		return ma3239Live(v.s, key, id, lim)
	}
	if key == "" {
		id = ""
	}
	const baseBudget = (4 << 20) - (64 << 10)
	var saved [32]ma3239Delta
	v.s.mu.Lock()
	if v.s.buckets["b"] == nil {
		v.s.mu.Unlock()
		return ma3239Page{}, errNoSuchBucket
	}
	base, count, rev := v.base, v.n, v.rev
	copy(saved[:count], v.delta[:count])
	if base == nil {
		if v.busy {
			v.s.mu.Unlock()
			return ma3239Live(v.s, key, id, lim)
		}
		v.busy = true
		v.s.mu.Unlock()
		a, ok := ma3227New(v.s, "b", baseBudget, v.after)
		var frozen ma3230Arena
		if ok {
			frozen, ok = ma3230Freeze(a, baseBudget)
		}
		v.s.mu.Lock()
		if ok && v.rev == rev && v.base == nil {
			v.base = &frozen
		}
		v.busy = false
		v.s.mu.Unlock()
		if !ok {
			return ma3239Live(v.s, key, id, lim)
		}
		base = &frozen
	} else {
		v.s.mu.Unlock()
	}
	edits := saved[:count]
	slices.SortFunc(edits, func(a, b ma3239Delta) int { return ma3239Cmp(a.row, b.row) })
	i := sort.Search(len(base.rows), func(i int) bool { r := ma3239Row(base, i); return afterMultipartMarker(r.key, r.id, key, id) })
	j := sort.Search(count, func(j int) bool { r := edits[j].row; return afterMultipartMarker(r.key, r.id, key, id) })
	out := ma3239Page{rows: make([]uploadXML, 0, min(lim, len(base.rows)-i+count-j))}
	for i < len(base.rows) || j < count {
		var row ma3239Identity
		switch {
		case j >= count || i < len(base.rows) && ma3239Cmp(ma3239Row(base, i), edits[j].row) < 0:
			row = ma3239Row(base, i)
			i++
		default:
			if i < len(base.rows) && ma3239Cmp(ma3239Row(base, i), edits[j].row) == 0 {
				i++
			}
			e := edits[j]
			j++
			if !e.live {
				continue
			}
			row = e.row
		}
		if len(out.rows) == lim {
			last := out.rows[lim-1]
			out.nextKey, out.nextID, out.truncated = last.Key, last.UploadId, true
			return out, nil
		}
		out.rows = append(out.rows, uploadXML{Key: row.key, UploadId: row.id, Initiated: row.stamp})
	}
	return out, nil
}
func ma3239Equal(a, b ma3239Page) bool {
	return a.nextKey == b.nextKey && a.nextID == b.nextID && a.truncated == b.truncated && slices.Equal(a.rows, b.rows)
}
func TestMA3239ExactDetachedOverlay(t *testing.T) {
	for label, f := range ma3216Load(t) {
		t.Run(label, func(t *testing.T) {
			s := ma3216Store(f)
			v := ma3239View{s: s}
			for i := 0; i < 128; i++ {
				if i > 0 {
					m := f.edits[(i*71)%len(f.edits)]
					v.change(m.u, m.live)
				}
				if i%9 == 0 {
					m := f.rows[(i*37)%len(f.rows)]
					v.change(m, false)
					v.change(m, true)
				}
				marker := f.rows[(i*13)%len(f.rows)]
				for _, n := range []int{1, 32, 1000} {
					p, e := v.page(marker.key, marker.uploadID, n)
					mustOK(t, e)
					exact, e := ma3239Live(s, marker.key, marker.uploadID, n)
					mustOK(t, e)
					if !ma3239Equal(p, exact) {
						t.Fatal("detached overlay disagrees", i, n)
					}
				}
			}
			v.base = nil
			v.n = 0
			clear(v.delta[:])
			before, e := ma3239Live(s, "", "", 32)
			mustOK(t, e)
			v.after = func() { v.change(&multipartUpload{bucket: "b", key: "!new", uploadID: "new"}, true) }
			seen, e := v.page("", "", 32)
			mustOK(t, e)
			if !ma3239Equal(before, seen) || v.base != nil {
				t.Fatal("stale capture was installed")
			}
			v.after = nil
			if next, e := v.page("", "", 32); e != nil || len(next.rows) == 0 || next.rows[0].Key != "!new" {
				t.Fatal("fresh detached view missed new item", e)
			}
			t.Log("MA3239 exact pages=384 and rejected stale capture")
		})
	}
}

var ma3239Sink ma3239Page

func BenchmarkMA3239ColdAndChurn(b *testing.B) {
	for label, f := range ma3216Load(b) {
		for _, edit := range []bool{false, true} {
			for _, mode := range []string{"live", "pointer", "detached"} {
				b.Run(fmt.Sprintf("%s/%v/%s", label, edit, mode), func(b *testing.B) {
					b.ReportAllocs()
					for j := 0; j < b.N; j++ {
						s := ma3216Store(f)
						d := ma3239View{s: s}
						p := ma3216View{source: s, cap: 32}
						for i := 0; i < 48; i++ {
							if edit && i > 0 {
								m := f.edits[(i*71)%len(f.edits)]
								if mode == "pointer" {
									p.change(m.u, m.live)
								} else {
									d.change(m.u, m.live)
								}
							}
							r := f.rows[(i*13)%len(f.rows)]
							var e error
							switch mode {
							case "detached":
								ma3239Sink, e = d.page(r.key, r.uploadID, 32)
							case "live":
								ma3239Sink, e = ma3239Live(s, r.key, r.uploadID, 32)
							default:
								h, err := p.page(r.key, r.uploadID, 32)
								e = err
								z := ma3239Page{make([]uploadXML, 0, len(h.uploads)), h.nextKeyMarker, h.nextUploadIDMarker, h.truncated}
								for _, u := range h.uploads {
									z.rows = append(z.rows, uploadXML{Key: u.key, UploadId: u.uploadID, Initiated: iso8601(u.createdAt)})
								}
								ma3239Sink = z
							}
							if e != nil {
								b.Fatal(e)
							}
						}
					}
				})
			}
		}
	}
}
