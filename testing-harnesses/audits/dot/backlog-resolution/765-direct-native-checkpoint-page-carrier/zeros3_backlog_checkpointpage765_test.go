package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type pageRef765 struct {
	Off         int64
	Raw, Stored uint32
	Codec       byte
	SHA         [32]byte
}
type view765 struct {
	Size      int64
	FullSHA   [32]byte
	Tail      []byte
	Obj, Hist []pageRef765
}
type pool765 struct {
	f           *os.File
	seen        map[[32]byte]pageRef765
	compress    bool
	read, reads int64
}

const head765 = 41

func (p *pool765) add(t *testing.T, b []byte) pageRef765 {
	t.Helper()
	h := sha256.Sum256(b)
	if r, ok := p.seen[h]; ok {
		return r
	}
	body := b
	codec := byte(0)
	if p.compress {
		z := cd390Zip(t, b)
		if len(z) < len(b) {
			body = z
			codec = 1
		}
	}
	off, e := p.f.Seek(0, io.SeekEnd)
	if e != nil {
		t.Fatal(e)
	}
	r := pageRef765{off, uint32(len(b)), uint32(len(body)), codec, h}
	var head [head765]byte
	copy(head[:32], h[:])
	binary.LittleEndian.PutUint32(head[32:36], r.Raw)
	binary.LittleEndian.PutUint32(head[36:40], r.Stored)
	head[40] = codec
	if n, e := p.f.Write(head[:]); e != nil || n != len(head) {
		t.Fatal(n, e)
	}
	if n, e := p.f.Write(body); e != nil || n != len(body) {
		t.Fatal(n, e)
	}
	p.seen[h] = r
	return r
}
func (p *pool765) page(r pageRef765, dir *nsTable, i int) ([]byte, error) {
	if r.Raw != dir.dir.Len[i] || r.Raw > nsMaxPage || r.Stored == 0 || r.Stored > r.Raw || r.Codec > 1 {
		return nil, fmt.Errorf("reference page geometry")
	}
	b := make([]byte, head765+int(r.Stored))
	if _, e := p.f.ReadAt(b, r.Off); e != nil {
		return nil, e
	}
	p.read += int64(len(b))
	p.reads++
	if [32]byte(b[:32]) != r.SHA || binary.LittleEndian.Uint32(b[32:36]) != r.Raw || binary.LittleEndian.Uint32(b[36:40]) != r.Stored || b[40] != r.Codec {
		return nil, fmt.Errorf("reference page header")
	}
	b = b[head765:]
	if r.Codec == 1 {
		z := flate.NewReader(bytes.NewReader(b))
		raw, e := io.ReadAll(io.LimitReader(z, int64(r.Raw)+1))
		z.Close()
		if e != nil {
			return nil, e
		}
		b = raw
	}
	if len(b) != int(r.Raw) || sha256.Sum256(b) != r.SHA || len(b) < 12 || crc32.Checksum(b[:len(b)-4], castagnoliTable) != binary.LittleEndian.Uint32(b[len(b)-4:]) {
		return nil, errNSCorrupt
	}
	var next []byte
	if i+1 < dir.pages() {
		next = dir.firstKey(i + 1)
	}
	if e := nsValidatePage(b, dir.firstKey(i), next); e != nil {
		return nil, e
	}
	return b, nil
}
func (p *pool765) point(t *nsTable, refs []pageRef765, key string, cache map[int][]byte) ([]byte, bool, error) {
	if t.pages() == 0 {
		return nil, false, nil
	}
	i := t.pageFor(key)
	b := cache[i]
	if b == nil {
		var e error
		b, e = p.page(refs[i], t, i)
		if e != nil {
			return nil, false, e
		}
		if cache != nil {
			if len(cache) >= 64 {
				clear(cache)
			}
			cache[i] = b
		}
	}
	page, e := nsParsePage(b)
	if e != nil {
		return nil, false, e
	}
	return page.find(key)
}
func TestBacklogCheckpointPage765(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.mu.Lock()
	s.ns.auto = false
	s.mu.Unlock()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 4096
	for j := 0; j < keys; j++ {
		if e = cd390Put(s, fmt.Sprintf("k/%06d", 2*j), []byte(fmt.Sprintf("fixture %d", j%57))); e != nil {
			t.Fatal(e)
		}
	}
	var pools [2]pool765
	for j := range pools {
		f, e := os.CreateTemp(s.root, "native-page-pool-")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		pools[j] = pool765{f: f, compress: j == 1, seen: map[[32]byte]pageRef765{}}
	}
	var viewBytes [2]int64
	var fullTotal int64
	var final [2]view765
	var last cd390Gen
	for epoch := 0; epoch < 6; epoch++ {
		if epoch > 0 {
			for j := 0; j < 48; j++ {
				k := (j*97 + epoch*13) % keys
				if e = cd390Put(s, fmt.Sprintf("k/%06d", 2*k), []byte(fmt.Sprintf("updated %d/%d", epoch, j))); e != nil {
					t.Fatal(e)
				}
			}
			if epoch >= 3 {
				for j := 0; j < 24; j++ {
					k := (j*113 + epoch*7) % keys
					if e = cd390Put(s, fmt.Sprintf("k/%06d", 2*k+1), []byte("insert")); e != nil {
						t.Fatal(e)
					}
				}
				for j := 0; j < 12; j++ {
					k := (j*131 + epoch*11) % keys
					if e = s.DeleteObject("b", fmt.Sprintf("k/%06d", 2*k)); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
		g := cd390Capture(t, s)
		last = g
		obj, hist := s.ns.gen.tables()
		fullTotal += int64(len(cd390Zip(t, g.raw)))
		for k := range pools {
			p := &pools[k]
			v := view765{Size: int64(len(g.raw)), FullSHA: sha256.Sum256(g.raw), Tail: g.tail}
			for i, page := range g.pages {
				r := p.add(t, page)
				if i < obj.pages() {
					v.Obj = append(v.Obj, r)
				} else {
					v.Hist = append(v.Hist, r)
				}
			}
			if len(v.Obj) != obj.pages() || len(v.Hist) != hist.pages() {
				t.Fatal("page counts")
			}
			if e = p.f.Sync(); e != nil {
				t.Fatal(e)
			}
			meta, e := json.Marshal(v)
			if e != nil {
				t.Fatal(e)
			}
			viewBytes[k] += int64(len(meta))
			// Validate persisted view representation through a separate decode. Native
			// directories are recovered from the exact existing trailer, not guessed.
			fn := filepath.Join(s.root, fmt.Sprintf("page-view-%d-%d.json", epoch, k))
			if e = os.WriteFile(fn, meta, 0600); e != nil {
				t.Fatal(e)
			}
			meta, e = os.ReadFile(fn)
			if e != nil {
				t.Fatal(e)
			}
			var reopened view765
			if e = json.Unmarshal(meta, &reopened); e != nil {
				t.Fatal(e)
			}
			sparse, e := os.CreateTemp(s.root, "view-trailer-")
			if e != nil {
				t.Fatal(e)
			}
			if e = sparse.Truncate(reopened.Size); e != nil {
				t.Fatal(e)
			}
			if _, e = sparse.WriteAt([]byte(nsGenMagic), 0); e != nil {
				t.Fatal(e)
			}
			if _, e = sparse.WriteAt(reopened.Tail, reopened.Size-int64(len(reopened.Tail))); e != nil {
				t.Fatal(e)
			}
			nm, off, e := readNSGenTrailer(sparse, reopened.Size-32)
			if e != nil {
				t.Fatal(e)
			}
			sparse.Close()
			os.Remove(sparse.Name())
			d1, e := nm.Obj.validate(int64(len(nsGenMagic)), off)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = nm.Hist.validate(d1, off); e != nil {
				t.Fatal(e)
			}
			ot, ht := &nsTable{dir: nm.Obj}, &nsTable{dir: nm.Hist}
			// Full exact native identity is still established before point reads;
			// this prototype does not eliminate native open validation.
			at := time.Now()
			var buf bytes.Buffer
			buf.WriteString(nsGenMagic)
			for j, tab := range []*nsTable{ot, ht} {
				refs := reopened.Obj
				if j == 1 {
					refs = reopened.Hist
				}
				for i, r := range refs {
					b, e := p.page(r, tab, i)
					if e != nil {
						t.Fatal(e)
					}
					buf.Write(b)
				}
			}
			buf.Write(reopened.Tail)
			if sha256.Sum256(buf.Bytes()) != reopened.FullSHA || !bytes.Equal(buf.Bytes(), g.raw) {
				t.Fatal("exact physical page replay")
			}
			f, e := os.CreateTemp(s.root, "full-replay-")
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.Write(buf.Bytes()); e != nil {
				t.Fatal(e)
			}
			ng, verify, e := openNSGen(f, s.ns.cache)
			if e != nil {
				t.Fatal(e)
			}
			if e = verify(); e != nil {
				t.Fatal(e)
			}
			if e = ng.check(); e != nil {
				t.Fatal("native complete page/row validation", e)
			}
			ng.release()
			os.Remove(f.Name())
			elapsed := time.Since(at)
			st, e := p.f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			final[k] = reopened
			t.Logf("page765 epoch=%d mode=%d pages=%d unique=%d carrier=%d views=%d total=%d fullzip=%d fullproof=%s", epoch, k, len(g.pages), len(p.seen), st.Size(), viewBytes[k], st.Size()+viewBytes[k], fullTotal, elapsed)
		}
	}
	obj, hist := s.ns.gen.tables()
	rng := rand.New(rand.NewPCG(765, 13))
	for j, tab := range []*nsTable{obj, hist} {
		var keys []string
		for k := range last.rows[j] {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(keys) == 0 {
			continue
		}
		var qs []string
		for i := 0; i < 512; i++ {
			if i%8 == 0 {
				qs = append(qs, fmt.Sprintf("missing/%06d", i))
			} else {
				qs = append(qs, keys[rng.IntN(len(keys))])
			}
		}
		for _, profile := range []string{"cold-direct", "bounded-repeat"} {
			for rep := 0; rep < 3; rep++ {
				for arm := 0; arm < 3; arm++ {
					mode := (rep + arm) % 3
					var cache map[int][]byte
					if profile == "bounded-repeat" {
						cache = map[int][]byte{}
					}
					var reads, used int64
					if mode > 0 {
						pools[mode-1].read, pools[mode-1].reads = 0, 0
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for pass := 0; pass < 2; pass++ {
						for _, q := range qs {
							var got []byte
							var ok bool
							if mode == 0 {
								if tab.pages() > 0 {
									i := tab.pageFor(q)
									body := cache[i]
									if body == nil {
										body, e = tab.readPage(i, nil)
										if e != nil {
											t.Fatal(e)
										}
										reads++
										used += int64(len(body))
										if cache != nil {
											if len(cache) >= 64 {
												clear(cache)
											}
											cache[i] = body
										}
									}
									p, e := nsParsePage(body)
									if e != nil {
										t.Fatal(e)
									}
									got, ok, e = p.find(q)
									if e != nil {
										t.Fatal(e)
									}
								}
							} else {
								refs := final[mode-1].Obj
								if j == 1 {
									refs = final[mode-1].Hist
								}
								got, ok, e = pools[mode-1].point(tab, refs, q, cache)
								if e != nil {
									t.Fatal(e)
								}
							}
							want, wok := last.rows[j][q]
							if ok != wok || !bytes.Equal(got, want) {
								t.Fatal("exact point row", j, q)
							}
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					if mode > 0 {
						reads, used = pools[mode-1].reads, pools[mode-1].read
					}
					t.Logf("point765 table=%d profile=%s mode=%d rep=%d calls=%d bytes=%d alloc=%d wall=%s", j, profile, mode, rep, reads, used, b.TotalAlloc-a.TotalAlloc, wall)
				}
			}
		}
	}
}
