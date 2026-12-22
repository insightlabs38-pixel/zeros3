package main

import (
	"bytes"
	"io"
	"sort"
	"testing"
)

// TestDF70PrefetchCachedPieces: a served authority read takes pieces the store chunk cache holds inline
// instead of on prefetch workers. Bytes, the request's piece accounting and the chunk cache's hit and
// miss counts must equal a read without prefetch.
func TestDF70PrefetchCachedPieces(t *testing.T) {
	l := authHistoryLab(t, 70, 4, 3<<20)
	l.migrate(AuthPolicy{AllowDelta: true, NoReadCost: true})
	l.reclaim()
	if !l.s.ccache.enabled() {
		t.Skip("chunk cache disabled")
	}
	type stats struct{ reads, bytes, shared, fetched, hits, misses int64 }
	read := func(key string, rng byteRange, pf bool) ([]byte, stats, bool) {
		defer func(v bool) { authPrefetch = v }(authPrefetch)
		authPrefetch = pf
		c0 := l.s.ccache.stats()
		rd := l.s.openObjectReader(l.man(key), rng)
		ar, _ := rd.(*primedReader)
		var out []byte
		for {
			p, err := rd.next()
			if err == io.EOF {
				break
			}
			if err != nil {
				rd.close()
				t.Fatalf("%s %v (prefetch %v): %v", key, rng, pf, err)
			}
			out = append(out, p...)
		}
		var st stats
		auth := false
		if ar != nil {
			if a, ok := ar.rd.(*authObjReader); ok {
				auth = true
				st = stats{a.ctx.st.pieceReads.Load(), a.ctx.st.pieceBytes.Load(), a.ctx.st.sharedHits.Load(), a.ctx.fetched, 0, 0}
			}
		}
		rd.close()
		c1 := l.s.ccache.stats()
		st.hits, st.misses = c1.Hits-c0.Hits, c1.Misses-c0.Misses
		return out, st, auth
	}
	// Two chunks that share a door slot are admitted or not by the order in which concurrent pieces arrive. With
	// empty doors a measured read admits nothing, so both start from the same cache state.
	forget := func() {
		for i := range l.s.ccache.shards {
			for j := range l.s.ccache.shards[i].door {
				l.s.ccache.shards[i].door[j].Store(0)
			}
		}
	}
	n := 0
	keys := make([]string, 0, len(l.want))
	for key := range l.want {
		keys = append(keys, key)
	}
	sort.Strings(keys) // one read order, so each run starts every read from the same cache state
	for _, key := range keys {
		want := l.want[key]
		size := int64(len(want))
		for _, r := range []byteRange{{0, size - 1}, {0, 4095}, {size / 3, size/3 + 65535}, {size / 2, size/2 + 1<<20}, {size - 3000, size - 1}} {
			read(key, r, false) // warm the chunk cache the same way for both reads
			read(key, r, false)
			forget()
			a, sa, auth := read(key, r, false)
			forget()
			b, sb, _ := read(key, r, true)
			if !bytes.Equal(a, want[r.start:r.end+1]) || !bytes.Equal(b, a) {
				t.Fatalf("%s %v: bytes differ", key, r)
			}
			if sa != sb {
				t.Fatalf("%s %v: accounting without prefetch %+v, with %+v", key, r, sa, sb)
			}
			if auth {
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("no read was served by an authority body")
	}
}
