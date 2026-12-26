package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type merkleFixture1811 map[string][]byte

func (m merkleFixture1811) get(id string) ([]byte, []string, error) {
	b, ok := m[id]
	if !ok {
		return nil, nil, fmt.Errorf("unknown fixture node")
	}
	kids, e := merkleKids(b)
	return b, kids, e
}
func fixtureMerkle1811(src []byte, n int, tag byte) ([]byte, error) {
	h := merkleHashes[tag]
	m := merkleFixture1811{}
	add := func(p []byte) string { k := string(h.sum(p)); m[k] = p; return k }
	keys := make([]string, n)
	for i := range keys {
		p := binary.AppendUvarint([]byte{1, 0}, uint64(i))
		at := (i * 137) % (len(src) - 128)
		p = append(p, src[at:at+128]...)
		keys[i] = add(p)
	}
	for len(keys) > 1 {
		var parents []string
		for i := 0; i < len(keys); i += 15 {
			k := append([]string(nil), keys[i:min(len(keys), i+15)]...)
			// Share the first existing child with neighboring branches, no duplicate
			// native archive node record; ordinary DAG visited exactly once.
			if i > 0 {
				k = append(k, keys[0])
			}
			p := binary.BigEndian.AppendUint16([]byte{2, 0}, uint16((1<<uint(len(k)))-1))
			for _, id := range k {
				p = binary.AppendUvarint(p, uint64(len(id)))
				p = append(p, id...)
			}
			parents = append(parents, add(p))
		}
		keys = parents
	}
	var out bytes.Buffer
	e := merkleSnapshot(m, keys[0], &out)
	return out.Bytes(), e
}
func TestBacklogNativeMerkleLastSHA1811(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, tag := range []byte{1, 2, 3, 4} {
		for _, n := range []int{256, 8192} {
			t.Run(fmt.Sprintf("tag%d/%d", tag, n), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				ok(e)
				defer func() { s.Close() }()
				ok(s.CreateBucket("fixture"))
				data, e := fixtureMerkle1811(src, n, tag)
				ok(e)
				scan, e := scanMerkle(bytes.NewReader(data), int64(len(data)))
				ok(e)
				if scan.tag != tag || len(scan.nodes) < n {
					t.Fatal("native scan", scan.tag, len(scan.nodes))
				}
				want := make([][32]byte, 0, len(scan.nodes))
				for _, x := range scan.nodes {
					want = append(want, x.sha)
				}
				_, e = s.PutObject("fixture", "snapshot", data, "", nil)
				ok(e)
				obj, body, e := s.GetObject("fixture", "snapshot")
				ok(e)
				if !bytes.Equal(body, data) {
					t.Fatal("ordinary body")
				}
				man, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
				ok(e)
				ok(s.repBuild(man))
				root, e := s.loadRepRoot(man.ManifestUUID)
				ok(e)
				if root.ObjSHA != sha256.Sum256(data) {
					t.Fatal("published root sha")
				}
				// Real native published root and component source, no in-memory stand-in.
				run := func(stock, expand bool) (int64, uint64) {
					rs := s.newRepSource(root.Descs, s.repDescLookup)
					defer rs.close()
					env := &repEnv{Src: rs, Limits: repProdLimits}
					rep, e := env.loadRep(root.Rep)
					ok(e)
					if rep.Kind != repKindMerkle {
						t.Fatal("root representation not Merkle")
					}
					var out bytes.Buffer
					var got [][32]byte
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					st := time.Now()
					c := env.call(root.Rep, rep, 1, nil, &out)
					if expand {
						emit := func(s [32]byte) { got = append(got, s) }
						if stock {
							e = stockMerkleDecoder1811{}.Expand(c, emit)
						} else {
							e = repMerkleDecoder{}.Expand(c, emit)
						}
					} else {
						if stock {
							e = stockMerkleDecoder1811{}.Decode(c)
						} else {
							e = repMerkleDecoder{}.Decode(c)
						}
					}
					ns := time.Since(st).Nanoseconds()
					runtime.ReadMemStats(&b)
					ok(e)
					if expand {
						if !slices.Equal(got, want) {
							t.Fatal("exact ordered physical closure", len(got), len(want))
						}
					} else if !bytes.Equal(out.Bytes(), data) {
						t.Fatal("decode bytes")
					}
					return ns, b.TotalAlloc - a.TotalAlloc
				}
				for _, exp := range []bool{false, true} {
					for trial := range 2 {
						for arm := range 2 {
							stock := (trial+arm)%2 == 0
							ns, alloc := run(stock, exp)
							t.Logf("tag=%d leaves=%d nodes=%d stock=%v expand=%v trial=%d ns=%d alloc=%d", tag, n, len(want), stock, exp, trial, ns, alloc)
						}
					}
				}
				// Actual public native reconstruction and reachability proof after reopen.
				s.Close()
				s, e = OpenStore(dir)
				ok(e)
				root, e = s.loadRepRoot(man.ManifestUUID)
				ok(e)
				rs := s.newRepSource(root.Descs, s.repDescLookup)
				env := &repEnv{Src: rs, Limits: repProdLimits}
				nn, sha, e := env.reconstruct(root.Rep, io.Discard)
				ok(e)
				rs.close()
				if nn != int64(len(data)) || sha != sha256.Sum256(data) {
					t.Fatal("reopen proof")
				}
				v, e := s.Verify(true)
				ok(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			})
		}
	}
}
