package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"testing"
)

type leaseVersion5170 struct {
	key, version string
	entry        *objectEntry
	body         []byte
	chunks       map[[32]byte]int64
	packs        map[string]packInfo
	loose        map[[32]byte]int64
	authMeta     map[[32]byte][]byte
}

func TestOfflineAuthorityLeaseRehydrate5177(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	r := os.Getenv("ZS_ROOT5177")
	goRoot := os.Getenv("ZS_GO_ROOT")
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	p, e := os.ReadFile(filepath.Join(r, "studies/5061/out/source.json"))
	must(e)
	must(json.Unmarshal(p, &inv))
	var corpus [][]byte
	for _, name := range []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go"} {
		var got []byte
		for _, x := range inv {
			if x.Name == name {
				got, e = os.ReadFile(filepath.Join(goRoot, "src", name))
				must(e)
				h := sha256.Sum256(got)
				if len(got) != x.Bytes || hex.EncodeToString(h[:]) != x.SHA256 {
					t.Fatal("source changed")
				}
				break
			}
		}
		if len(got) < 256<<10 {
			t.Fatal("missing source", name, len(got))
		}
		corpus = append(corpus, got)
	}
	s, e := OpenStore(t.TempDir())
	must(e)

	must(s.CreateBucket("archive-lease-fixture"))
	must(s.KeepVersions("archive-lease-fixture"))
	v1 := bytes.Clone(corpus[0][:min(len(corpus[0]), 1<<20)])
	v2 := bytes.Clone(v1)
	for i := 4096; i+32 < len(v2); i += 32768 {
		j := (i * 17) % (len(corpus[1]) - 32)
		copy(v2[i:i+32], corpus[1][j:j+32])
	}
	if bytes.Equal(v1, v2) {
		t.Fatal("mutation vacuous")
	}
	v3 := bytes.Clone(corpus[2][:min(len(corpus[2]), 1<<20)])
	plans := []struct {
		key  string
		body []byte
	}{{"versioned", v1}, {"alias-a", v1}, {"versioned", v2}, {"independent", v3}, {"alias-b", v2}}
	var versions []leaseVersion5170
	for _, p := range plans {
		obj, e := s.PutObject("archive-lease-fixture", p.key, p.body, "application/octet-stream", nil)
		must(e)
		versions = append(versions, leaseVersion5170{key: p.key, version: obj.manifestUUID, entry: obj, body: p.body})
	}
	report, e := s.AuthorityMigrate(AuthPolicy{Bucket: "archive-lease-fixture", Order: "oldest", Tier: "archive", Strategy: "mixed", AllowRep: true, AllowDelta: true, MinObject: 4096, MinSaving: .001, Workers: 1, Apply: true})
	must(e)
	t.Logf("native migration objects=%d admitted=%d pinned=%d keptCDC=%d added=%d", report.Objects, report.Admitted, report.Pinned, report.KeptCDC, report.AddedBytes)
	if report.Admitted == 0 {
		t.Fatal("actual native authority admission absent; no authoritative closure claim")
	}
	type receipt struct {
		Key, Version                  string
		Manifest                      []byte
		ManifestSHA, BodySHA, WireSHA [32]byte
		Size                          int64
		Auth                          [][32]byte
		Chunks                        []chunkRef
	}
	cache := t.TempDir()
	chdir := filepath.Join(cache, "chunks")
	rd := filepath.Join(cache, "records")
	must(os.Mkdir(chdir, 0700))
	must(os.Mkdir(rd, 0700))
	path := func(dir string, x [32]byte) string { return filepath.Join(dir, hex.EncodeToString(x[:])) }
	unique := map[[32]byte]int64{}
	metas := map[[32]byte]int{}
	var receipts []receipt
	for i, v := range versions {
		m, raw, e := s.readManifestSHA(v.version, v.entry.manifestSHA256)
		must(e)
		if sha256.Sum256(raw) != v.entry.manifestSHA256 || isPagedManifest(raw) {
			t.Fatal("expected exact small native manifest")
		}
		h, e := decodeHexSHA256(m.ObjectSHA256)
		must(e)
		if h != sha256.Sum256(v.body) {
			t.Fatal("manifest content")
		}
		z := receipt{Key: v.key, Version: v.version, Manifest: raw, ManifestSHA: v.entry.manifestSHA256, BodySHA: h, Size: int64(len(v.body))}
		ac, e := s.authLoad(h)
		must(e)
		if ac != nil {
			rs, e := s.authClosureOrder(h, nil)
			must(e)
			w, e := s.planAuthorityClosure(rs, nil)
			must(e)
			for _, a := range rs {
				b, e := a.marshal()
				must(e)
				q := sha256.Sum256(b)
				z.Auth = append(z.Auth, q)
				if metas[q] == 0 {
					must(os.WriteFile(path(rd, q), b, 0600))
					metas[q] = len(b)
				}
			}
			z.Chunks = w.chunks
			var stock bytes.Buffer
			must(s.ExportAuthorityClosure(h, &stock))
			z.WireSHA = sha256.Sum256(stock.Bytes())
		} else {
			z.Chunks = m.Chunks
		}
		for _, c := range z.Chunks {
			h, e := decodeHexSHA256(c.SHA256)
			must(e)
			if n, ok := unique[h]; ok {
				if n != c.Length {
					t.Fatal("length")
				}
				continue
			}
			b, e := s.casRead(h)
			must(e)
			if int64(len(b)) != c.Length || sha256.Sum256(b) != h {
				t.Fatal("source chunk proof")
			}
			must(os.WriteFile(path(chdir, h), b, 0600))
			unique[h] = c.Length
		}
		b, e := json.Marshal(z)
		must(e)
		must(os.WriteFile(filepath.Join(cache, fmt.Sprintf("%d.json", i)), b, 0600))
		receipts = append(receipts, z)
	}
	if len(receipts[0].Auth) == 0 || len(receipts[2].Auth) < 2 || len(receipts[3].Auth) != 0 || receipts[0].WireSHA != receipts[1].WireSHA || receipts[2].WireSHA != receipts[4].WireSHA {
		t.Fatal("nonvacuous source closure")
	}
	// No methods on the source after this point. The copied artefacts are the only
	// reconstruction inputs; original bodies are independent comparison oracles.
	must(s.Close())
	var total, metaBytes int64
	for _, n := range unique {
		total += n
	}
	for _, n := range metas {
		metaBytes += int64(n)
	}
	for i, want := range receipts {
		var z receipt
		b, e := os.ReadFile(filepath.Join(cache, fmt.Sprintf("%d.json", i)))
		must(e)
		must(json.Unmarshal(b, &z))
		if z.ManifestSHA != want.ManifestSHA || z.BodySHA != want.BodySHA || z.Key != want.Key || z.Version != want.Version {
			t.Fatal("receipt identity")
		}
		m, e := parseBundleManifest(z.Version, z.Manifest, z.ManifestSHA)
		must(e)
		if m.ObjectSHA256 != hex.EncodeToString(z.BodySHA[:]) || m.TotalLength != z.Size {
			t.Fatal("manifest binding")
		}
		dstDir := t.TempDir()
		dst, e := OpenStore(dstDir)
		must(e)
		var reconstructed bytes.Buffer
		if len(z.Auth) > 0 {
			wire := append([]byte{}, authXferMagic...)
			wire = binary.AppendUvarint(wire, uint64(len(z.Auth)))
			for _, a := range z.Auth {
				p, e := os.ReadFile(path(rd, a))
				must(e)
				if sha256.Sum256(p) != a {
					t.Fatal("metadata digest")
				}
				wire = binary.AppendUvarint(wire, uint64(len(p)))
				wire = append(wire, p...)
			}
			wire = binary.AppendUvarint(wire, uint64(len(z.Chunks)))
			for _, c := range z.Chunks {
				h, e := decodeHexSHA256(c.SHA256)
				must(e)
				p, e := os.ReadFile(path(chdir, h))
				must(e)
				if int64(len(p)) != c.Length || sha256.Sum256(p) != h {
					t.Fatal("leased chunk")
				}
				wire = append(wire, h[:]...)
				wire = binary.AppendUvarint(wire, uint64(len(p)))
				wire = append(wire, p...)
			}
			tail := sha256.Sum256(wire)
			wire = append(wire, tail[:]...)
			if sha256.Sum256(wire) != z.WireSHA {
				t.Fatal("stock native wire mismatch")
			}
			must(dst.ImportAuthorityClosure(bytes.NewReader(wire)))
			must(dst.Close())
			dst, e = OpenStore(dstDir)
			must(e)
			// Authority publication may normalize internal record generation; the body
			// and native manifest commitments remain exact.
			var read func(int64, int64) []byte
			read = func(lo, hi int64) []byte {
				rr, e := dst.authOpenServedFor(m, z.ManifestSHA, byteRange{start: lo, end: hi - 1}, false)
				must(e)
				if rr == nil {
					t.Fatal("absent authoritative reader")
				}
				defer rr.close()
				var out bytes.Buffer
				for {
					p, e := rr.next()
					out.Write(p)
					if e == io.EOF {
						break
					}
					must(e)
				}
				return out.Bytes()
			}
			reconstructed.Write(read(0, z.Size))
			for _, lo := range []int64{0, z.Size / 2, z.Size - 4096} {
				if !bytes.Equal(read(lo, lo+4096), versions[i].body[lo:lo+4096]) {
					t.Fatal("range mismatch")
				}
			}
			if dst.auth.fallbacks.Load() != 0 {
				t.Fatal("fallback")
			}
			t.Logf("version=%d authoritative=true records=%d chunks=%d native_wire=%d exact=true ranges=3", i, len(z.Auth), len(z.Chunks), len(wire))
		} else {
			for _, c := range m.Chunks {
				h, e := decodeHexSHA256(c.SHA256)
				must(e)
				p, e := os.ReadFile(path(chdir, h))
				must(e)
				if sha256.Sum256(p) != h || int64(len(p)) != c.Length {
					t.Fatal("ordinary copied chunk")
				}
				_, e = dst.casWriteSum(h, p)
				must(e)
				got, e := dst.casRead(h)
				must(e)
				reconstructed.Write(got)
			}
			t.Logf("version=%d authoritative=false chunks=%d exact=true", i, len(z.Chunks))
		}
		if int64(reconstructed.Len()) != z.Size || sha256.Sum256(reconstructed.Bytes()) != z.BodySHA || !bytes.Equal(reconstructed.Bytes(), versions[i].body) {
			t.Fatal("offline recipient data")
		}
		must(dst.Close())
	}
	t.Logf("source_closed=true exact_independent_targets=%d union_chunks=%d union_chunk_bytes=%d union_authority_records=%d union_metadata_bytes=%d", len(receipts), len(unique), total, len(metas), metaBytes)
}
