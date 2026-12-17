package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

const registryDigestSlot4636 = "0000000000000000000000000000000000000000000000000000000000000000"
const registryDigestSuffix4636 = ",\"sha256\":\"" + registryDigestSlot4636 + "\"}"

func sealRemoteRegistry4636(g *remoteRegistry) ([]byte, error) {
	if e := g.validate(); e != nil {
		return nil, e
	}
	cp := *g
	cp.Sum = registryDigestSlot4636
	data, e := json.Marshal(&cp)
	if e != nil || !bytes.HasSuffix(data, []byte(registryDigestSuffix4636)) {
		return sealJSON(g, &g.Sum)
	}
	off := len(data) - len(registryDigestSlot4636) - 2
	end := off + len(registryDigestSlot4636)
	h := sha256.New()
	h.Write(data[:off])
	h.Write(data[end:])
	var sum [32]byte
	h.Sum(sum[:0])
	hex.Encode(data[off:end], sum[:])
	g.Sum = string(data[off:end])
	return data, nil
}

func newRegistry4636(n, r int, escape bool) *remoteRegistry {
	id := func(i int) string { return fmt.Sprintf("20261216-120000-%016x", i) }
	g := &remoteRegistry{Format: remoteRegistryVersion, Repository: strings.Repeat("a", 32), StoreID: "seal-audit",
		Bucket: "remote", Generation: 1, OwnerEpoch: 1, Instance: strings.Repeat("b", 32),
		Roots: make([]remoteRootRef, n), Released: make([]remoteReleased, r)}
	digest := strings.Repeat("c", 64)
	source := "regular"
	if escape {
		source = "unicode \u2028 \u2029 \u03bb \u001F &<\\\x22\n"
		g.Prefix = source
	}
	for i := range g.Roots {
		g.Roots[i] = remoteRootRef{ID: id(i * 2), ManifestSHA256: digest, ManifestBytes: 120, InventorySHA256: digest, Objects: 1, ObjectBytes: 29, Created: "2026-12-16T12:00:00Z", Source: source}
	}
	for i := range g.Released {
		g.Released[i] = remoteReleased{ID: id(i*2 + 1), Released: "2026-12-16T12:01:00Z"}
	}
	return g
}

func TestMA4636TypedRegistrySeal(t *testing.T) {
	f := [2]func(*remoteRegistry) ([]byte, error){(*remoteRegistry).encode, sealRemoteRegistry4636}
	for _, shape := range []struct {
		n, r   int
		escape bool
	}{
		{0, 0, false}, {1, 1, true}, {128, 8, true}, {4096, 1024, false}, {32768, 4096, false},
	} {
		g := newRegistry4636(shape.n, shape.r, shape.escape)
		want, e := g.encode()
		if e != nil || len(want) > remoteRegistryMaxBytes {
			t.Fatal("fixture", e, len(want))
		}
		sump := g.Sum
		exact := func(raw []byte, g *remoteRegistry, err error) {
			t.Helper()
			if err != nil || !bytes.Equal(want, raw) || g.Sum != sump {
				t.Fatal("canonical bytes/digest changed", shape, err)
			}
		}
		for _, fn := range f {
			x := *g
			x.Sum = "stale"
			got, e := fn(&x)
			exact(got, &x, e)
			prev, e := decodeRemoteRegistry(got)
			if e != nil || prev.Sum != sump {
				t.Fatal("cannot open with old reader", shape, e)
			}
			z, e := prev.encode()
			exact(z, prev, e)
		}
		for round := 0; round < 4; round++ {
			for j := 0; j < 2; j++ {
				i := (j + round) % 2
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				start := time.Now()
				for range 4 {
					got, e := f[i](g)
					exact(got, g, e)
				}
				dt := time.Since(start)
				runtime.ReadMemStats(&y)
				t.Logf("MA4636 roots=%d rel=%d escape=%t round=%d variant=%t wire=%d alloc_per=%d ns_per=%d", shape.n, shape.r, shape.escape, round, i == 1, len(want), (y.TotalAlloc-x.TotalAlloc)/4, dt.Nanoseconds()/4)
			}
		}
	}
	for _, apply := range []func(*remoteRegistry){
		func(g *remoteRegistry) { g.Generation = 2 },
		func(g *remoteRegistry) { g.Released = nil },
		func(g *remoteRegistry) { g.Released[0].ID = g.Roots[0].ID },
	} {
		g := newRegistry4636(4, 2, false)
		g.Sum = "prior"
		apply(g)
		a, x := f[0](g)
		b, y := f[1](g)
		if x == nil || fmt.Sprint(x) != fmt.Sprint(y) || a != nil || b != nil || g.Sum != "prior" {
			t.Fatal("validation refusal changed", x, y, g.Sum)
		}
	}
}
