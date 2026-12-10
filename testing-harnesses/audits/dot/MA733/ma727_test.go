package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func ma727History(t *testing.T, s *Store, start string) ([]string, int) {
	t.Helper()
	s.mu.Lock()
	v, release, e := s.nsHistoryView(start)
	s.mu.Unlock()
	mustOK(t, e)
	defer release()
	n := len(v.layers)
	rows, e := s.collectHistory(v)
	mustOK(t, e)
	if v.next() {
		t.Fatal("not exhausted")
	}
	after, e := s.collectHistory(v)
	mustOK(t, e)
	if after != nil {
		t.Fatal("exhausted history should be nil")
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = fmt.Sprintf("%s\x00%s:%s:%s:%d", r.bucket, r.key, r.entry.versionID, r.entry.manifestUUID, r.entry.seq)
	}
	return out, n
}
func TestMA727Composition(t *testing.T) {
	const N = 375
	prefix := strings.Repeat("long-dotted-prefix/", 6)
	key := func(i int) string { return fmt.Sprintf("%s%04d", prefix, i) }
	root := t.TempDir()
	w, e := openStore(root, true, true)
	mustOK(t, e)
	mustOK(t, w.CreateBucket("b"))
	for rev := range 3 {
		for i := range N {
			_, e = w.PutObject("b", key(i), p1cBody(rev*N+i, 180), "", nil)
			mustOK(t, e)
		}
	}
	w.sealSegments()
	mustOK(t, w.nsConsolidate(true))
	for _, i := range []int{29, 199, 371} {
		_, e = w.PutObject("b", key(i), []byte("journal tail"), "", nil)
		mustOK(t, e)
	}
	w.sealSegments()
	mustOK(t, w.Close())

	var full []string
	for _, ckpt := range []bool{false, true} {
		r, e := openStore(root, false, ckpt)
		mustOK(t, e)
		mustOK(t, r.Degraded())
		if (r.ns.gen != nil) != ckpt {
			t.Fatal("fixture adopted wrong checkpoint state")
		}
		got, layers := ma727History(t, r, "")
		if len(got) != 2*N+3 {
			t.Fatalf("full history=%d, layers=%d", len(got), layers)
		}
		if !ckpt {
			full = got
			if layers != 1 {
				t.Fatal("not singleton replay")
			}
		} else if !reflect.DeepEqual(got, full) {
			t.Fatal("checkpoint differs")
		}
		for _, start := range []int{29, 187, 371, N} {
			got, _ := ma727History(t, r, nsKey("b", key(start)))
			var expected []string
			for _, identity := range full {
				original := strings.SplitN(identity, ":", 2)[0]
				if original >= nsKey("b", key(start)) {
					expected = append(expected, identity)
				}
			}
			if len(got) != len(expected) || (len(got) > 0 && !reflect.DeepEqual(got, expected)) {
				t.Fatalf("suffix %d: %d != %d", start, len(got), len(expected))
			}
		}
		for _, start := range []int{0, 29, 190, N - 21} {
			page, e := r.ListObjectsV2("b", prefix, "", key(start), 20)
			mustOK(t, e)
			if len(page.contents) != 20 {
				t.Fatal("wrong page length")
			}
			for i, row := range page.contents {
				if row.key != key(start+i+1) {
					t.Fatalf("key %d: %q", i, row.key)
				}
			}
		}
		mustOK(t, r.Close())
	}
}
