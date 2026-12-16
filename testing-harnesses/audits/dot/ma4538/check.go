package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func ok4538(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4538ColdDictionarySource(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	ok4538(t, e)
	defer s.Close()
	// Tiny exact native dictionaries, both with authentic existing duplicate
	// records; no compression-policy or read-integrity override.
	type fixture struct {
		d   *packDict
		idx int32
	}
	var out []fixture
	for n := 0; n < 2; n++ {
		text := bytes.Repeat([]byte(fmt.Sprintf("native-fixture/%d: deterministic records with repeated metadata\n", n)), 512)
		d := newNativeDict(text, nil)
		if d == nil {
			t.Fatal("native dictionary did not encode")
		}
		b, e := s.newPackBuilder(tierHot, nil, 4)
		ok4538(t, e)
		b.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
		record := bytes.Repeat([]byte(fmt.Sprintf("payload/%d\n", n)), 2048)
		b.addEncoded(sha256.Sum256(record), len(record), record, packCodecRaw)
		cp := append([]byte(nativeDictCopyMagic), d.stream...)
		b.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), cp, packCodecNativeDict)
		path, entries, e := b.Finish()
		ok4538(t, e)
		pin := b.sum
		_, e = s.publishPackExact(tierHot, path, entries, &pin)
		ok4538(t, e)
		st := s.packSnap()
		var hits [4]packLoc
		ls := st.appendLocs(hits[:0], d.sha)
		if len(ls) < 1 {
			t.Fatal("native locator missing")
		}
		out = append(out, fixture{d, ls[0].pack})
	}
	st := s.packSnap()
	var count atomic.Int64
	for _, hold := range []bool{false, true} {
		test := func() {
			// Remove only these test fixtures' dictionary pointers and their FIFO keys.
			packDicts.Lock()
			kept := packDicts.order[:0]
			for _, k := range packDicts.order {
				if k.path == st.packs[out[0].idx].path || k.path == st.packs[out[1].idx].path {
					delete(packDicts.m, k)
				} else {
					kept = append(kept, k)
				}
			}
			clear(packDicts.order[len(kept):])
			packDicts.order = kept
			packDicts.Unlock()
			count.Store(0)
			ma4538Observe = func(packDictKey) {
				count.Add(1)
				if hold {
					time.Sleep(3 * time.Millisecond)
				}
			}
			defer func() { ma4538Observe = nil }()
			const readers = 32
			launch := make(chan struct{})
			got := make(chan error, readers)
			var wg sync.WaitGroup
			for i := 0; i < readers; i++ {
				f := out[i%2]
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-launch
					d, e := st.dictFor(f.idx)(f.d.sha)
					if e == nil && (d.model == nil || !bytes.Equal(d.data, f.d.data) || sha256.Sum256(d.data) != f.d.sha) {
						e = fmt.Errorf("dictionary bytes or model differ")
					}
					got <- e
				}()
			}
			close(launch)
			wg.Wait()
			close(got)
			for e := range got {
				ok4538(t, e)
			}
			fetched := count.Load()
			for _, f := range out {
				_, e := st.dictFor(f.idx)(f.d.sha)
				ok4538(t, e)
			}
			if fetched < 2 || fetched > readers || count.Load() != fetched {
				t.Fatal("warm source or cold count", fetched, count.Load())
			}
			t.Logf("MA4538 delayed=%t clients=%d identities=2 cold_source_calls=%d warm_source_calls=0", hold, readers, fetched)
		}
		test()
	}
}
