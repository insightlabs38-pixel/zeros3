package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type cache3923 struct {
	limit, used int64
	m           map[[32]byte][]byte
	order       [][32]byte
}

func newCache3923(limit int64) *cache3923 { return &cache3923{limit: limit, m: map[[32]byte][]byte{}} }
func (c *cache3923) clone() *cache3923 {
	n := newCache3923(c.limit)
	n.used = c.used
	n.order = slices.Clone(c.order)
	for k, v := range c.m {
		n.m[k] = v
	}
	return n
}
func (c *cache3923) get(id [32]byte) []byte {
	v := c.m[id]
	if v != nil {
		at := slices.Index(c.order, id)
		c.order = append(slices.Delete(c.order, at, at+1), id)
	}
	return v
}
func (c *cache3923) add(id [32]byte, v []byte) {
	if int64(len(v)) > c.limit {
		return
	}
	if c.get(id) != nil {
		return
	}
	for c.used+int64(len(v)) > c.limit {
		old := c.order[0]
		c.order = c.order[1:]
		c.used -= int64(len(c.m[old]))
		delete(c.m, old)
	}
	c.m[id] = v
	c.used += int64(len(v))
	c.order = append(c.order, id)
}

// Test-only delta encoding retains the exact canonical request and root header.
// Per piece: digest, original length, kind (inline/reference), then new bytes.
func delta3923(input []byte, prefixLen int, c *cache3923, encode bool) (out []byte, refs int, e error) {
	take := func(n int) ([]byte, error) {
		if n < 0 || n > len(input) {
			return nil, fmt.Errorf("short frame")
		}
		v := input[:n]
		input = input[n:]
		return v, nil
	}
	num := func() (int, error) {
		v, e := take(4)
		if e != nil {
			return 0, e
		}
		return int(binary.LittleEndian.Uint32(v)), nil
	}
	if !encode {
		m, e := take(8)
		if e != nil || string(m) != "ZS3FTRD1" {
			return nil, 0, fmt.Errorf("delta magic")
		}
	} else {
		out = append(out, "ZS3FTRD1"...)
	}
	prefix, e := take(prefixLen)
	if e != nil {
		return nil, 0, e
	}
	out = append(out, prefix...)
	n, e := num()
	if e != nil {
		return nil, 0, e
	}
	root, e := take(n)
	if e != nil {
		return nil, 0, e
	}
	out = binary.LittleEndian.AppendUint32(out, uint32(n))
	out = append(out, root...)
	count, e := num()
	if e != nil || count > len(input)/36 {
		return nil, 0, fmt.Errorf("count")
	}
	out = binary.LittleEndian.AppendUint32(out, uint32(count))
	var prev [32]byte
	for i := 0; i < count; i++ {
		raw, e := take(32)
		if e != nil {
			return nil, 0, e
		}
		id := [32]byte(raw)
		if i > 0 && bytes.Compare(prev[:], id[:]) >= 0 {
			return nil, 0, fmt.Errorf("order")
		}
		prev = id
		n, e := num()
		if e != nil || n < 1 || n > cdcMaxChunkSize {
			return nil, 0, fmt.Errorf("piece length")
		}
		out = append(out, id[:]...)
		out = binary.LittleEndian.AppendUint32(out, uint32(n))
		if encode {
			v, e := take(n)
			if e != nil || sha256.Sum256(v) != id {
				return nil, 0, fmt.Errorf("source piece")
			}
			if prior := c.get(id); prior != nil {
				if !bytes.Equal(prior, v) {
					return nil, 0, fmt.Errorf("cache mismatch")
				}
				out = append(out, 1)
				refs++
			} else {
				out = append(out, 0)
				out = append(out, v...)
				c.add(id, v)
			}
		} else {
			k, e := take(1)
			if e != nil {
				return nil, 0, e
			}
			var v []byte
			if k[0] == 1 {
				v = c.get(id)
				if len(v) != n || sha256.Sum256(v) != id {
					return nil, 0, fmt.Errorf("unavailable reference")
				}
				refs++
			} else if k[0] == 0 {
				v, e = take(n)
				if e != nil || sha256.Sum256(v) != id {
					return nil, 0, fmt.Errorf("inline digest")
				}
				c.add(id, v)
			} else {
				return nil, 0, fmt.Errorf("kind")
			}
			out = append(out, v...)
		}
	}
	if len(input) != 0 {
		return nil, 0, fmt.Errorf("trailing bytes")
	}
	return out, refs, nil
}
func TestBacklogScopedNativeProofCache3923(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type span struct {
		Offset, Length int64
		SHA            string
	}
	type pin struct {
		File, SHA string
		Size      int64
	}
	type scope struct {
		File   string
		Ranges []span `json:"source_ranges"`
	}
	var arp []pin
	var arc []scope
	b, e := os.ReadFile("/tmp/zs-resume/studies/3909/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &arp))
	b, e = os.ReadFile("/tmp/zs-resume/studies/3909/out/result.json")
	must(e)
	must(json.Unmarshal(b, &arc))
	var sql struct {
		Files   []pin
		Results []struct {
			File   string
			Ranges []span
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3919/out/result.json")
	must(e)
	must(json.Unmarshal(b, &sql))
	var sqc []scope
	for _, x := range sql.Results {
		sqc = append(sqc, scope{File: x.File, Ranges: x.Ranges})
	}
	for _, a := range []struct {
		name, dir string
		pins      []pin
		cases     []scope
	}{{"parquet", os.Getenv("ZS3923_ARROW"), arp, arc}, {"sqlite", os.Getenv("ZS3923_SQL"), sql.Files, sqc}} {
		t.Run(a.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			w, e := s.fileTreeNew()
			must(e)
			for _, p := range a.pins {
				path := filepath.Join(a.dir, p.File)
				raw, e := os.ReadFile(path)
				must(e)
				if int64(len(raw)) != p.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
					t.Fatal("source")
				}
				f, e := w.OpenFile("/"+p.File, os.O_CREATE|os.O_WRONLY, 0600)
				must(e)
				n, e := f.WriteAt(raw, 0)
				must(e)
				if n != len(raw) {
					t.Fatal("short write")
				}
				must(f.Close())
				must(os.Remove(path))
			}
			root, e := w.Commit()
			must(e)
			must(w.Close())
			type frame struct {
				raw       []byte
				prefixLen int
				q         []FileTreeProofRange
				selected  int64
				spans     []span
			}
			var frames []frame
			var rawTotal, oldWrapped, logical int64
			for _, c := range a.cases {
				f := frame{spans: c.Ranges}
				for _, r := range c.Ranges {
					f.q = append(f.q, FileTreeProofRange{"/" + c.File, r.Offset, r.Length})
					f.selected += r.Length
				}
				prefix, e := ftProofRequest(f.q, 32<<20, f.selected)
				must(e)
				f.prefixLen = len(prefix)
				f.raw, e = s.FileTreeRangeProof(root.Tree, root.Gen, f.q, 32<<20, f.selected)
				must(e)
				wire, e := EncodeRangeProofTransport(f.raw, 32<<20, int64(len(f.raw)))
				must(e)
				oldWrapped += int64(len(wire))
				rawTotal += int64(len(f.raw))
				logical += f.selected
				frames = append(frames, f)
			}
			z, e := s.Verify(true)
			must(e)
			if !z.OK() {
				t.Fatal(z.Issues)
			}
			must(s.FileTreeDelete(root.Tree))
			for _, cap := range []int64{0, 256 << 10, 1 << 20, 4 << 20, 16 << 20} {
				sender, receiver := newCache3923(cap), newCache3923(cap)
				var deltaTotal, wrappedTotal, peak int64
				var references int
				wrongCacheChecked := false
				for _, f := range frames {
					sc, rc := sender.clone(), receiver.clone()
					delta, refs, e := delta3923(f.raw, f.prefixLen, sc, true)
					must(e)
					references += refs
					wire, e := EncodeRangeProofTransport(delta, 32<<20, int64(len(delta)))
					must(e)
					expanded, e := DecodeRangeProofTransport(wire, int64(len(wire)), int64(len(delta)))
					must(e)
					if !bytes.Equal(expanded, delta) {
						t.Fatal("wrapper equality")
					}
					raw, refs2, e := delta3923(expanded, f.prefixLen, rc, false)
					must(e)
					if refs2 != refs || !bytes.Equal(raw, f.raw) {
						t.Fatal("canonical original")
					}
					if refs > 0 && !wrongCacheChecked {
						if _, _, e = delta3923(expanded, f.prefixLen, newCache3923(cap), false); e == nil {
							t.Fatal("missing receiver cache")
						}
						wrongCacheChecked = true
					}
					got, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, f.q, raw, int64(len(raw)), f.selected)
					must(e)
					if len(got) != len(f.spans) {
						t.Fatal("scope")
					}
					for j, v := range got {
						r := f.spans[j]
						if !v.Found || int64(len(v.Data)) != r.Length || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != r.SHA {
							t.Fatal("verified selection")
						}
					}
					// Only commit receiver/sender state after exact native scoped verification.
					receiver, sender = rc, sc
					if sender.used != receiver.used || sender.used > cap {
						t.Fatal("cache bound")
					}
					peak = max(peak, sender.used)
					deltaTotal += int64(len(delta))
					wrappedTotal += int64(len(wire))
				}
				t.Logf("actual cache corpus=%s cap=%d logical=%d original=%d baselineWrapped=%d delta=%d deltaWrapped=%d references=%d peak=%d", a.name, cap, logical, rawTotal, oldWrapped, deltaTotal, wrappedTotal, references, peak)
			}
		})
	}
}
