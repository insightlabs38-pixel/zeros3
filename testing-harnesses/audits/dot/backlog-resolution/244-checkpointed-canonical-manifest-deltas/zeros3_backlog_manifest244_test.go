package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type chain244Ref struct{ Root, Manifest [32]byte }
type chain244Lane struct {
	interval      int
	s             *Store
	roots         []chain244Ref
	prev          [32]byte
	bytes         int64
	stage         time.Duration
	files0, files int
	alloc0, alloc int64
}

func chain244Encode(m manifestV1, canonical []byte, prior [32]byte, prefix int, full bool) ([]byte, error) {
	b := []byte("ZC244")
	want := sha256.Sum256(canonical)
	if full {
		b = append(b, 0)
		b = append(b, want[:]...)
		return append(b, canonical...), nil
	}
	if prefix < 0 || prefix > len(m.Chunks) {
		return nil, fmt.Errorf("prefix")
	}
	b = append(b, 1)
	b = append(b, want[:]...)
	b = append(b, prior[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(prefix))
	suffix := m.Chunks[prefix:]
	m.Chunks = nil
	meta, e := json.Marshal(m)
	if e != nil {
		return nil, e
	}
	b = binary.LittleEndian.AppendUint32(b, uint32(len(meta)))
	b = binary.LittleEndian.AppendUint32(b, uint32(len(suffix)))
	b = append(b, meta...)
	for _, r := range suffix {
		id, e := hex.DecodeString(r.SHA256)
		if e != nil || len(id) != 32 || r.Length < 0 || r.Length > math.MaxUint32 {
			return nil, fmt.Errorf("row")
		}
		b = append(b, id...)
		b = binary.LittleEndian.AppendUint32(b, uint32(r.Length))
	}
	return b, nil
}

type chain244Reader struct {
	s, canonical *Store
	calls        int
	bytes        int64
	maxDepth     int
}

func (r *chain244Reader) read(id [32]byte, depth int) (manifestV1, []byte, error) {
	if depth >= r.maxDepth {
		return manifestV1{}, nil, fmt.Errorf("chain bound")
	}
	d, e := r.s.casRead(id)
	r.calls++
	r.bytes += int64(len(d))
	if e != nil || len(d) < 38 || sha256.Sum256(d) != id || string(d[:5]) != "ZC244" {
		return manifestV1{}, nil, fmt.Errorf("root proof %v", e)
	}
	var want [32]byte
	copy(want[:], d[6:38])
	if d[5] == 0 {
		raw := d[38:]
		var m manifestV1
		if sha256.Sum256(raw) != want {
			return m, nil, fmt.Errorf("base canonical sha")
		}
		if e = unmarshalManifest(raw, &m); e != nil {
			return m, nil, e
		}
		return m, raw, nil
	}
	if d[5] != 1 || len(d) < 82 {
		return manifestV1{}, nil, fmt.Errorf("delta header")
	}
	var prev [32]byte
	copy(prev[:], d[38:70])
	p, nm, ns := int(binary.LittleEndian.Uint32(d[70:74])), int(binary.LittleEndian.Uint32(d[74:78])), int(binary.LittleEndian.Uint32(d[78:82]))
	if p < 0 || nm < 0 || ns < 0 || p+ns > maxManifestBin/36 || nm > len(d)-82 || ns != (len(d)-82-nm)/36 || len(d)-82-nm != 36*ns {
		return manifestV1{}, nil, fmt.Errorf("delta geometry")
	}
	old, _, e := r.read(prev, depth+1)
	if e != nil {
		return manifestV1{}, nil, e
	}
	if p > len(old.Chunks) {
		return manifestV1{}, nil, fmt.Errorf("prior rows")
	}
	var m manifestV1
	if e = json.Unmarshal(d[82:82+nm], &m); e != nil || len(m.Chunks) != 0 {
		return manifestV1{}, nil, fmt.Errorf("metadata %v", e)
	}
	// Prior rows are from a private fully verified reconstruction.
	m.Chunks = old.Chunks[:p]
	rest := d[82+nm:]
	for i := 0; i < ns; i++ {
		m.Chunks = append(m.Chunks, chunkRef{SHA256: hex.EncodeToString(rest[36*i : 36*i+32]), Length: int64(binary.LittleEndian.Uint32(rest[36*i+32 : 36*i+36]))})
	}
	var sum int64
	for _, row := range m.Chunks {
		if row.Length < 0 || sum > math.MaxInt64-row.Length {
			return manifestV1{}, nil, fmt.Errorf("row aggregate")
		}
		sum += row.Length
	}
	if sum != m.TotalLength {
		return manifestV1{}, nil, fmt.Errorf("object length")
	}
	raw, e := r.canonical.marshalManifest(m)
	if e != nil || sha256.Sum256(raw) != want {
		return manifestV1{}, nil, fmt.Errorf("canonical delta sha %v", e)
	}
	return m, raw, nil
}
func chain244FileCost(t *testing.T, path string) (files int, alloc int64) {
	t.Helper()
	e := filepath.WalkDir(path, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			files++
			alloc += allocatedBytes(p)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return
}
func chain244Stage(t *testing.T, s *Store, raw []byte) {
	t.Helper()
	done := s.beginOp()
	defer done()
	k := s.newComponentSink()
	defer k.Abort()
	if e := k.add(sha256.Sum256(raw), raw); e != nil {
		t.Fatal(e)
	}
	if e := k.Flush(); e != nil {
		t.Fatal(e)
	}
}
func TestBacklogManifest244Chain(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_244_ROOT")
	for _, fam := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, fam))
		if e != nil {
			t.Fatal(e)
		}
		for _, size := range []int{8 << 20, 128 << 20} {
			t.Run(fmt.Sprintf("%s/%d", filepath.Base(fam), size), func(t *testing.T) {
				const steps = 128
				body := make([]byte, size+steps*2048)
				for off := 0; off < len(body); {
					off += copy(body[off:], raw)
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				base, e := os.MkdirTemp(root, "chain244-")
				if e != nil {
					t.Fatal(e)
				}
				defer os.RemoveAll(base)
				var lanes []chain244Lane
				for _, interval := range []int{1, 8, 32, 128} {
					k, e := OpenStore(filepath.Join(base, fmt.Sprint(interval)))
					if e != nil {
						t.Fatal(e)
					}
					files, alloc := chain244FileCost(t, k.root)
					lanes = append(lanes, chain244Lane{interval: interval, s: k, files0: files, alloc0: alloc})
				}
				var prior []chunkRef
				var prefix int
				feed := func(off, n, i int) {
					done := s.beginOp()
					o, e := s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(off), size: int64(n), id: fmt.Sprint(i)}, bytes.NewReader(body[off:off+n]))
					done()
					if e != nil {
						t.Fatal(e)
					}
					m, b, e := s.readManifestSHA(o.manifestUUID, o.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					if prefix > len(m.Chunks) || !slices.Equal(prior[:prefix], m.Chunks[:prefix]) {
						t.Fatal("native prefix proof")
					}
					for j := range lanes {
						l := &lanes[(i+j)%len(lanes)]
						encoded, e := chain244Encode(m, b, l.prev, prefix, i%l.interval == 0)
						if e != nil {
							t.Fatal(e)
						}
						at := time.Now()
						chain244Stage(t, l.s, encoded)
						l.stage += time.Since(at)
						l.bytes += int64(len(encoded))
						l.prev = sha256.Sum256(encoded)
						l.roots = append(l.roots, chain244Ref{l.prev, o.manifestSHA256})
					}
					st := s.appendStates.get(o.manifestSHA256)
					if st == nil {
						t.Fatal("native append state")
					}
					prefix = st.stable
					prior = m.Chunks
				}
				feed(0, size, 0)
				off := size
				for i := 1; i <= steps; i++ {
					n := 256 + (i%8)*256
					feed(off, n, i)
					off += n
				}
				for j := range lanes {
					l := &lanes[j]
					l.files, l.alloc = chain244FileCost(t, l.s.root)
					rd := l.s.root
					if e = l.s.Close(); e != nil {
						t.Fatal(e)
					}
					l.s, e = OpenStore(rd)
					if e != nil {
						t.Fatal(e)
					}
					r := &chain244Reader{s: l.s, canonical: s, maxDepth: l.interval}
					at := time.Now()
					for _, root := range l.roots {
						_, raw, e := r.read(root.Root, 0)
						if e != nil || sha256.Sum256(raw) != root.Manifest {
							t.Fatal("reopened canonical", l.interval, e)
						}
					}
					wall := time.Since(at)
					t.Logf("family=%s size=%d interval=%d roots=%d logical=%d allocated=%d files=%d stage=%s restore_all=%s read_calls=%d read_bytes=%d", filepath.Base(fam), size, l.interval, len(l.roots), l.bytes, l.alloc-l.alloc0, l.files-l.files0, l.stage, wall, r.calls, r.bytes)
					if e = l.s.Close(); e != nil {
						t.Fatal(e)
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				_, m, e := s.headServed("b", "log")
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(off))
				if e != nil || !bytes.Equal(got, body[:off]) {
					t.Fatal("native final body", e)
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal(e, v.Issues)
				}
			})
		}
	}
}
