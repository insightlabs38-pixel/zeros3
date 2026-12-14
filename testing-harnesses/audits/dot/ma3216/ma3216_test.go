package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"
	"testing"
)

type ma3216Edit struct {
	u    *multipartUpload
	live bool
}
type ma3216View struct {
	source       *Store
	base         []*multipartUpload
	edits        [32]ma3216Edit
	count        int
	version      uint64
	cap          int
	warms        int
	afterCapture func()
}

func ma3216Cmp(a, b *multipartUpload) int {
	return cmp.Or(cmp.Compare(a.key, b.key), cmp.Compare(a.uploadID, b.uploadID))
}
func (v *ma3216View) change(row *multipartUpload, live bool) {
	v.source.mu.Lock()
	defer v.source.mu.Unlock()
	if live {
		v.source.uploads[row.uploadID] = row
	} else {
		delete(v.source.uploads, row.uploadID)
	}
	v.version++
	if row.bucket != "b" || v.base == nil {
		return
	}
	for i := 0; i < v.count; i++ {
		if v.edits[i].u.uploadID == row.uploadID {
			v.edits[i] = ma3216Edit{row, live}
			return
		}
	}
	if v.count >= v.cap {
		v.base = nil
		clear(v.edits[:])
		v.count = 0
		return
	}
	v.edits[v.count] = ma3216Edit{row, live}
	v.count++
}
func (v *ma3216View) page(key, id string, lim int) (p listMultipartUploadsPage, e error) {
	if lim <= 0 {
		return v.source.ListMultipartUploads("b", "", "", key, id, lim)
	}
	if key == "" {
		id = ""
	}
	var copyEdits [32]ma3216Edit
	v.source.mu.Lock()
	rows, count, rev := v.base, v.count, v.version
	copy(copyEdits[:count], v.edits[:count])
	if rows == nil {
		rows = make([]*multipartUpload, 0, min(65536, len(v.source.uploads)))
		for _, u := range v.source.uploads {
			if u.bucket == "b" {
				if len(rows) == 65536 {
					v.source.mu.Unlock()
					return v.source.ListMultipartUploads("b", "", "", key, id, lim)
				}
				rows = append(rows, u)
			}
		}
		v.source.mu.Unlock()
		if v.afterCapture != nil {
			v.afterCapture()
		}
		slices.SortFunc(rows, ma3216Cmp)
		v.source.mu.Lock()
		if v.version == rev && v.base == nil {
			v.base = rows
			v.warms++
		}
	}
	v.source.mu.Unlock()
	edits := copyEdits[:count]
	slices.SortFunc(edits, func(a, b ma3216Edit) int { return ma3216Cmp(a.u, b.u) })
	i := sort.Search(len(rows), func(i int) bool { return afterMultipartMarker(rows[i].key, rows[i].uploadID, key, id) })
	j := sort.Search(count, func(i int) bool { return afterMultipartMarker(edits[i].u.key, edits[i].u.uploadID, key, id) })
	p.uploads = make([]*multipartUpload, 0, min(lim, len(rows)-i+count-j))
	for i < len(rows) || j < count {
		var x *multipartUpload
		switch {
		case j >= count || (i < len(rows) && ma3216Cmp(rows[i], edits[j].u) < 0):
			x = rows[i]
			i++
		default:
			if i < len(rows) && ma3216Cmp(rows[i], edits[j].u) == 0 {
				i++
			}
			ch := edits[j]
			j++
			if !ch.live {
				continue
			}
			x = ch.u
		}
		if len(p.uploads) == lim {
			p.truncated = true
			last := p.uploads[lim-1]
			p.nextKeyMarker, p.nextUploadIDMarker = last.key, last.uploadID
			return
		}
		p.uploads = append(p.uploads, x)
	}
	return
}

type ma3216Fixture struct {
	rows  []*multipartUpload
	edits []ma3216Edit
}

func ma3216Load(t testing.TB) map[string]ma3216Fixture {
	t.Helper()
	raw, e := os.ReadFile(os.Getenv("MA3216_INPUT"))
	if e != nil {
		t.Fatal(e)
	}
	data := map[string][]string{}
	if e := json.Unmarshal(raw, &data); e != nil {
		t.Fatal(e)
	}
	out := map[string]ma3216Fixture{}
	for label, names := range map[string][2]string{"curl": {"curl-8.22.0.tar.gz", "curl-8.24.0.tar.gz"}, "libarchive": {"libarchive-3.8.7.tar.gz", "libarchive-3.8.9.tar.gz"}} {
		a, b := map[string]*multipartUpload{}, map[string]*multipartUpload{}
		for i, set := range []map[string]*multipartUpload{a, b} {
			for _, k := range data[names[i]] {
				dup := 1
				if len(k)%19 == 0 {
					dup = 2
				}
				for n := 0; n < dup; n++ {
					id := fmt.Sprintf("%s/%d", k, n)
					set[id] = &multipartUpload{bucket: "b", key: k, uploadID: id}
				}
			}
		}
		var f ma3216Fixture
		for id, x := range a {
			f.rows = append(f.rows, x)
			if b[id] == nil {
				f.edits = append(f.edits, ma3216Edit{x, false})
			}
		}
		for id, x := range b {
			if a[id] == nil {
				f.edits = append(f.edits, ma3216Edit{x, true})
			}
		}
		slices.SortFunc(f.rows, ma3216Cmp)
		slices.SortFunc(f.edits, func(a, b ma3216Edit) int { return ma3216Cmp(a.u, b.u) })
		out[label] = f
	}
	return out
}
func ma3216Store(f ma3216Fixture) *Store {
	s := &Store{buckets: map[string]*bucketEntry{"b": {}}, uploads: make(map[string]*multipartUpload, len(f.rows))}
	for _, u := range f.rows {
		s.uploads[u.uploadID] = u
	}
	return s
}
func ma3216Equal(a, b listMultipartUploadsPage) bool {
	return a.truncated == b.truncated && a.nextKeyMarker == b.nextKeyMarker && a.nextUploadIDMarker == b.nextUploadIDMarker && slices.Equal(a.uploads, b.uploads)
}
func TestMA3216ExactFlatRoster(t *testing.T) {
	for label, f := range ma3216Load(t) {
		t.Run(label, func(t *testing.T) {
			for _, mode := range []int{0, 32} {
				v := ma3216View{source: ma3216Store(f), cap: mode}
				for i := 0; i < 150; i++ {
					if i > 0 {
						m := f.edits[(i*71)%len(f.edits)]
						v.change(m.u, m.live)
					}
					if i%7 == 0 {
						u := f.rows[(i*37)%len(f.rows)]
						v.change(u, false)
						v.change(u, true)
					}
					if i%11 == 0 {
						v.change(&multipartUpload{bucket: "other", key: "x", uploadID: "other"}, true)
					}
					key, id := "", "unused"
					if i%3 != 0 {
						u := f.rows[(i*37)%len(f.rows)]
						key, id = u.key, u.uploadID
					}
					for _, lim := range []int{1, 32, 1000} {
						got, e := v.page(key, id, lim)
						mustOK(t, e)
						want, e := v.source.ListMultipartUploads("b", "", "", key, id, lim)
						mustOK(t, e)
						if !ma3216Equal(got, want) {
							t.Fatalf("%s cap=%d step=%d limit=%d cursor=%q/%q", label, mode, i, lim, key, id)
						}
					}
				}
				t.Logf("MA3216 exact pages=450 cap=%d rebuilds=%d", mode, v.warms)
			}
		})
	}
}
func TestMA3216CaptureFailsClosed(t *testing.T) {
	f := ma3216Load(t)["curl"]
	v := ma3216View{source: ma3216Store(f), cap: 32}
	before, e := v.source.ListMultipartUploads("b", "", "", "", "", 32)
	mustOK(t, e)
	added := &multipartUpload{bucket: "b", key: "!first", uploadID: "new"}
	v.afterCapture = func() { v.change(added, true) }
	p, e := v.page("", "", 32)
	mustOK(t, e)
	if !ma3216Equal(p, before) || v.base != nil {
		t.Fatal("mixed snapshot or installed stale roster")
	}
	v.afterCapture = nil
	p, e = v.page("", "", 32)
	mustOK(t, e)
	if len(p.uploads) == 0 || p.uploads[0] != added || v.base == nil {
		t.Fatal("new membership was lost")
	}
}

func BenchmarkMA3216Roster(b *testing.B) {
	for label, f := range ma3216Load(b) {
		for _, churn := range []bool{false, true} {
			for _, mode := range []string{"live", "eager", "bounded"} {
				b.Run(fmt.Sprintf("%s/%v/%s", label, churn, mode), func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						v := ma3216View{source: ma3216Store(f)}
						if mode == "bounded" {
							v.cap = 32
						}
						for j := 0; j < 64; j++ {
							if churn && j > 0 {
								m := f.edits[(j*71)%len(f.edits)]
								v.change(m.u, m.live)
							}
							u := f.rows[(j*113)%len(f.rows)]
							var e error
							if mode == "live" {
								_, e = v.source.ListMultipartUploads("b", "", "", u.key, u.uploadID, 32)
							} else {
								_, e = v.page(u.key, u.uploadID, 32)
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
