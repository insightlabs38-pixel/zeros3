package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// TestDF77SuffixMatchesReplay: a checkpointed open applies a journal suffix
// of overwrites (with history), deletes, re-creations, repeated keys and
// deletes of absent keys spread over every page, with existence learned
// without decoding rows and the page cache seeded by adoption's check, and
// must equal a full replay (rows, history, bucket counts) under every cache
// budget: none (no seeding, every page read on demand), one shard's worth of
// a few pages (partial seeding, evictions during apply), and the default.
func TestDF77SuffixMatchesReplay(t *testing.T) {
	dir := t.TempDir()
	s := b3Store(t, dir, true)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("c"))
	r := rand.New(rand.NewSource(77))
	key := func(i int) string {
		switch i % 4 {
		case 0:
			return fmt.Sprintf("dir%02d/key-%06d", i%37, i)
		case 1:
			return fmt.Sprintf("ünï/çødé/%06d/%s", i, "ξ")
		case 2:
			return fmt.Sprintf("long/%0200d", i)
		}
		return fmt.Sprintf("k%06d", i)
	}
	visible := map[string]bool{}
	for i := range 3000 {
		b := []string{"b", "c"}[i%2]
		mustPutObject(t, s, b, key(i), []byte{byte(i)}, "text/plain", nil)
		visible[b+"/"+key(i)] = true
	}
	mustOK(t, s.nsConsolidate(true))
	if s.ns.gen == nil || s.ns.obj.pages() < 8 {
		t.Fatal("expected a published multi-page generation")
	}
	mustOK(t, s.Close())

	s = b3Store(t, dir, true)
	for i := range 2500 {
		b := []string{"b", "c"}[r.Intn(2)]
		k := key(r.Intn(3300)) // some keys beyond the table: creations
		if i%97 == 0 {
			k = key(5) // one key updated over and over
		}
		switch r.Intn(5) {
		case 0, 1:
			err := s.DeleteObject(b, k)
			if err != nil && !(errors.Is(err, errNoSuchKey) && !visible[b+"/"+k]) {
				t.Fatalf("delete %s/%s: visible %v, %v", b, k, visible[b+"/"+k], err)
			}
			delete(visible, b+"/"+k)
		default:
			mustPutObject(t, s, b, k, []byte{byte(i), 1}, "text/plain", nil)
			visible[b+"/"+k] = true
		}
	}
	mustOK(t, s.Close())
	want := map[string]int{}
	for k := range visible {
		want[k[:1]]++
	}

	full, err := openStore(dir, false, false)
	mustOK(t, err)
	ref := nsDump(t, full)
	mustOK(t, full.Close())
	for _, mib := range []string{"0", "1", "32"} {
		t.Run("cache="+mib, func(t *testing.T) {
			t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", mib)
			s, err := openStore(dir, false, true)
			mustOK(t, err)
			defer s.Close()
			if s.ns.gen == nil || s.ns.overlayLen() == 0 {
				t.Fatalf("no checkpoint with a suffix: gen %v, overlay %d", s.ns.gen != nil, s.ns.overlayLen())
			}
			for b, n := range want {
				if s.buckets[b].count != n {
					t.Fatalf("bucket %s: count %d, model %d", b, s.buckets[b].count, n)
				}
			}
			if got := nsDump(t, s); got != ref {
				t.Fatal("checkpoint + suffix differs from the full replay")
			}
		})
	}
}

// df77Page lays out sorted, distinct keys as one namespace page (the writer's
// format: restarts every nsRestartEvery rows, prefix-compressed keys).
func df77Page(keys []string) []byte {
	var page []byte
	var restarts []uint32
	last := ""
	for i, k := range keys {
		shared := 0
		if i%nsRestartEvery == 0 {
			restarts = append(restarts, uint32(len(page)))
		} else {
			for shared < min(len(last), len(k)) && last[shared] == k[shared] {
				shared++
			}
		}
		page = binary.AppendUvarint(page, uint64(shared))
		page = binary.AppendUvarint(page, uint64(len(k)-shared))
		page = binary.AppendUvarint(page, uint64(len(k)%5))
		page = append(page, k[shared:]...)
		page = append(page, strings.Repeat("p", len(k)%5)...)
		last = k
	}
	for _, r := range restarts {
		page = binary.LittleEndian.AppendUint32(page, r)
	}
	page = binary.LittleEndian.AppendUint32(page, uint32(len(restarts)))
	page = binary.LittleEndian.AppendUint32(page, uint32(len(keys)))
	return binary.LittleEndian.AppendUint32(page, crc32.Checksum(page, castagnoliTable))
}

// df77FindRef is the materializing scan find replaced (DF77).
func df77FindRef(p nsPage, key string) ([]byte, bool, error) {
	pos, err := p.startFor(key)
	if err != nil {
		return nil, false, err
	}
	var k []byte
	for pos < len(p.rows) {
		var payload []byte
		if pos, k, payload, err = p.row(pos, k); err != nil {
			return nil, false, err
		}
		if c := nsCmpBS(k, key); c == 0 {
			return payload, true, nil
		} else if c > 0 {
			return nil, false, nil
		}
	}
	return nil, false, nil
}

func df77CheckFind(t testing.TB, keys []string, probes []string) {
	slices.Sort(keys)
	keys = slices.Compact(keys)
	if len(keys) == 0 {
		return
	}
	b := df77Page(keys)
	if err := nsValidatePage(b, []byte(keys[0]), nil); err != nil {
		return // not a page a generation can hold (keys need the bucket separator)
	}
	p, err := nsParsePage(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range append(probes, keys...) {
		got, ok, err := p.find(k)
		want, wok, werr := df77FindRef(p, k)
		if ok != wok || !bytes.Equal(got, want) || (err == nil) != (werr == nil) {
			t.Fatalf("find(%q): %q %v %v, reference %q %v %v", k, got, ok, err, want, wok, werr)
		}
		if ok != slices.Contains(keys, k) {
			t.Fatalf("find(%q) = %v", k, ok)
		}
	}
}

// TestDF77PageFind: the non-materializing scan equals the reference on pages
// of shared-prefix, high-entropy, short, long and non-ASCII keys, for present
// keys, absent keys between, before and after them, and prefixes and
// extensions of present keys.
func TestDF77PageFind(t *testing.T) {
	r := rand.New(rand.NewSource(7701))
	alpha := []string{"a", "b", "/", "\x00", "ü", "z", "aa", "\xff"}
	for range 400 {
		var keys []string
		n := 1 + r.Intn(120)
		for range n {
			var k strings.Builder
			k.WriteString("b\x00")
			for range r.Intn(12) {
				k.WriteString(alpha[r.Intn(len(alpha))])
			}
			if r.Intn(4) == 0 {
				fmt.Fprintf(&k, "%x", r.Uint64())
			}
			keys = append(keys, k.String())
		}
		var probes []string
		for _, k := range keys {
			probes = append(probes, k[:r.Intn(len(k)+1)], k+"a", k+"\x00", k[:len(k)-1]+"\xff")
		}
		probes = append(probes, "", "a", "b", "b\x00", "c", "\xff\xff")
		df77CheckFind(t, keys, probes)
	}
}

func FuzzDF77PageFind(f *testing.F) {
	f.Add([]byte("b\x00a\nb\x00ab\nb\x00b"), []byte("b\x00aa"))
	f.Add([]byte("x\nxy\nxyz\ny"), []byte("xz"))
	f.Fuzz(func(t *testing.T, list, probe []byte) {
		keys := strings.Split(string(list), "\n")
		if len(keys) > 400 {
			return
		}
		df77CheckFind(t, keys, []string{string(probe)})
	})
}
