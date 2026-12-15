package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"
)

var ma3806Mode int

type ma3834Witness struct {
	id           [32]byte
	header, tail []byte
	size         int64
}

func TestMA3834CarIndexRetention(t *testing.T) {
	defer func() { ma3806Mode = 0 }()
	m := newRepMem()
	fixtures := make([]ma3834Witness, 0, 36)
	for g := range 36 {
		blocks := repTestBlocks(2048, 33, int64(383400+g))
		v1 := repTestCAR(blocks)
		raw := repTestCARv2(v1, blocks)
		p, e := buildCAR(bytes.NewReader(raw), int64(len(raw)))
		mustOK(t, e)
		if p.indexMode != carIndexDerived {
			t.Fatal("expected derived v2 index")
		}
		hd, tb, tl := p.marshalParts()
		for _, r := range p.refs {
			if m.put(raw[r.srcOff:r.srcOff+r.length]) != r.sum {
				t.Fatal("verified block fixture mismatch")
			}
		}
		recipe := append(binary.AppendUvarint(nil, uint64(len(hd))), hd...)
		recipe = append(recipe, tl...)
		rep := &repObject{Kind: repKindCAR, Size: int64(len(raw)), Recipe: recipe}
		for i := 0; i < len(tb); i += 64 << 10 {
			part := tb[i:min(i+64<<10, len(tb))]
			rep.Members = append(rep.Members, repMember{Role: repStored, SHA: m.put(part), Size: int64(len(part))})
		}
		fixtures = append(fixtures, ma3834Witness{m.putRep(rep), bytes.Clone(raw[:64]), bytes.Clone(raw[len(raw)-64:]), int64(len(raw))})
	}
	prime := &repEnv{Src: m, Limits: repProdLimits}
	touch := func(env *repEnv, x ma3834Witness, tail bool) {
		c, e := env.open(x.id)
		mustOK(t, e)
		off := int64(0)
		want := x.header
		if tail {
			off = x.size - int64(len(x.tail))
			want = x.tail
		}
		var out bytes.Buffer
		mustOK(t, carReadRange(c, off, int64(len(want)), &out))
		if !bytes.Equal(out.Bytes(), want) {
			t.Fatal("CAR metadata range differs")
		}
	}
	for _, x := range fixtures {
		touch(prime, x, false)
		touch(prime, x, true)
	}
	type record struct {
		charged, memo         int64
		entries, heads, tails int
	}
	for _, cap := range []int64{4 << 20, repReadCacheBytes} {
		for _, mixed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%dKiB-mixed%t", cap>>10, mixed), func(t *testing.T) {
				var seen [2]record
				for mode := range 2 {
					ma3806Mode = mode
					cache := newRepReadCache(cap)
					env := &repEnv{Src: m, Limits: repProdLimits, Cache: cache}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					for i, x := range fixtures {
						touch(env, x, false)
						if mixed && i%4 == 0 {
							touch(env, x, true)
						}
					}
					for i, x := range fixtures {
						if i%7 == 2 {
							touch(env, x, false)
							if mixed && i%4 == 0 {
								touch(env, x, true)
							}
						}
					}
					runtime.GC()
					runtime.ReadMemStats(&b)
					cache.mu.Lock()
					r := record{charged: cache.cost, entries: len(cache.derived)}
					for i, x := range fixtures {
						if entry, ok := cache.derived[x.id]; ok {
							p, ok := entry.v.(*carRep)
							if !ok {
								t.Fatal("wrong memo type")
							}
							r.memo += int64(len(p.idxMemo))
							if mixed && i%4 == 0 {
								r.tails++
								if len(p.idxMemo) == 0 {
									t.Fatal("real trailer missing cached index")
								}
							}
							if !(mixed && i%4 == 0) {
								r.heads++
								if (len(p.idxMemo) > 0) != (mode == 0) {
									t.Fatal("header-only memo ownership mismatch")
								}
							}
						}
					}
					cache.mu.Unlock()
					if r.charged > cap || r.entries == 0 || r.heads == 0 {
						t.Fatalf("unexpected admission %+v", r)
					}
					seen[mode] = r
					t.Logf("MA3834 ownership cap=%d mixed=%t arm=%d entries=%d headers=%d trailers=%d memo=%d charged=%d heap_delta=%d", cap, mixed, mode, r.entries, r.heads, r.tails, r.memo, r.charged, int64(b.HeapAlloc)-int64(a.HeapAlloc))
					cache.purge()
					runtime.KeepAlive(env)
					runtime.KeepAlive(m)
				}
				x, y := seen[0], seen[1]
				if x.entries != y.entries || x.charged != y.charged || x.heads != y.heads || x.tails != y.tails || y.memo >= x.memo {
					t.Fatalf("ownership contract differs %+v %+v", x, y)
				}
				t.Logf("MA3834 exact: headers and trailers with validated index ownership across both arms")
			})
		}
	}
}
