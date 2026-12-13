// Private archive-fixture proof: not a ZeroS3 on-disk format.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"syscall"
)

type pageItem struct {
	sum  [32]byte
	body []byte
}
type pageLoc struct {
	path string
	off  int64
	n    int
}
type shelf struct {
	dir                        string
	cap                        int
	compact                    bool
	next                       int
	index                      map[[32]byte]pageLoc
	fsyncs, written, rewritten int64
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func diskBytes(path string) int64 {
	st, e := os.Stat(path)
	must(e)
	return st.Sys().(*syscall.Stat_t).Blocks * 512
}
func digestPage(p pageItem) {
	if sha256.Sum256(p.body) != p.sum {
		panic("page bytes differ from expected digest")
	}
}

func (s *shelf) write(items []pageItem, rewrite bool) {
	for len(items) > 0 {
		cut, n := 0, 8
		if s.cap == 0 {
			cut = 1
		} else {
			for cut < len(items) && (cut == 0 || n+36+len(items[cut].body) <= s.cap) {
				n += 36 + len(items[cut].body)
				cut++
			}
		}
		bunch := items[:cut]
		items = items[cut:]
		f, e := os.CreateTemp(s.dir, "stage-")
		must(e)
		name := fmt.Sprintf("pack-%06d", s.next)
		s.next++
		path := filepath.Join(s.dir, name)
		var off int64
		if s.cap == 0 {
			path = filepath.Join(s.dir, hex.EncodeToString(bunch[0].sum[:]))
		} else {
			hdr := binary.BigEndian.AppendUint32([]byte("PPLB"), uint32(cut))
			_, e = f.Write(hdr)
			must(e)
			off = int64(len(hdr))
		}
		for _, item := range bunch {
			digestPage(item)
			if s.cap != 0 {
				h := binary.BigEndian.AppendUint32(append([]byte(nil), item.sum[:]...), uint32(len(item.body)))
				_, e = f.Write(h)
				must(e)
				off += int64(len(h))
			}
			_, e = f.Write(item.body)
			must(e)
			s.index[item.sum] = pageLoc{path, off, len(item.body)}
			off += int64(len(item.body))
		}
		must(f.Sync())
		s.fsyncs++
		must(f.Close())
		must(os.Rename(f.Name(), path))
		s.written += diskBytes(path)
		if rewrite {
			s.rewritten += diskBytes(path)
		}
	}
	d, e := os.Open(s.dir)
	must(e)
	must(d.Sync())
	must(d.Close())
}

func (s *shelf) readOne(sum [32]byte, l pageLoc) pageItem {
	f, e := os.Open(l.path)
	must(e)
	defer f.Close()
	b := make([]byte, l.n)
	_, e = f.ReadAt(b, l.off)
	must(e)
	v := pageItem{sum, b}
	digestPage(v)
	return v
}

type indexedPage struct {
	sum [32]byte
	loc pageLoc
}

func (s *shelf) groups() map[string][]indexedPage {
	out := map[string][]indexedPage{}
	for k, l := range s.index {
		out[l.path] = append(out[l.path], indexedPage{k, l})
	}
	for _, x := range out {
		slices.SortFunc(x, func(a, b indexedPage) int {
			if a.loc.off < b.loc.off {
				return -1
			}
			if a.loc.off > b.loc.off {
				return 1
			}
			return 0
		})
	}
	return out
}
func (s *shelf) prune(live map[[32]byte]bool) {
	groups := s.groups()
	files := make([]string, 0, len(groups))
	for path := range groups {
		files = append(files, path)
	}
	slices.Sort(files)
	var compact []pageItem
	retire := []string{}
	for _, path := range files {
		rows := groups[path]
		total, remaining := 0, 0
		for _, x := range rows {
			total += x.loc.n
			if live[x.sum] {
				remaining += x.loc.n
			}
		}
		if remaining != 0 && (!s.compact || 4*remaining > total) {
			continue
		}
		for _, x := range rows {
			if live[x.sum] {
				compact = append(compact, s.readOne(x.sum, x.loc))
			}
			delete(s.index, x.sum)
		}
		retire = append(retire, path)
	}
	s.write(compact, true)
	for _, name := range retire {
		must(os.Remove(name))
	}
	d, e := os.Open(s.dir)
	must(e)
	must(d.Sync())
	must(d.Close())
	for h := range live {
		if _, ok := s.index[h]; !ok {
			panic("a retained digest lost storage")
		}
	}
}

func (s *shelf) reopen() {
	files, e := os.ReadDir(s.dir)
	must(e)
	fresh := map[[32]byte]pageLoc{}
	for _, entry := range files {
		path := filepath.Join(s.dir, entry.Name())
		st, e := entry.Info()
		must(e)
		if s.cap == 0 {
			raw, e := hex.DecodeString(entry.Name())
			must(e)
			if len(raw) != 32 {
				panic("wrong loose identity")
			}
			fresh[[32]byte(raw)] = pageLoc{path, 0, int(st.Size())}
			continue
		}
		f, e := os.Open(path)
		must(e)
		var header [8]byte
		_, e = f.ReadAt(header[:], 0)
		must(e)
		if string(header[:4]) != "PPLB" {
			panic("bad private pack magic")
		}
		n := int(binary.BigEndian.Uint32(header[4:]))
		off := int64(8)
		for i := 0; i < n; i++ {
			var rec [36]byte
			_, e = f.ReadAt(rec[:], off)
			must(e)
			off += 36
			size := int(binary.BigEndian.Uint32(rec[32:]))
			sum := [32]byte(rec[:32])
			if size < 1 || size > metaPageLimit || off+int64(size) > st.Size() {
				panic("bad private pack bounds")
			}
			if _, seen := fresh[sum]; seen {
				panic("duplicate steady-state packed page")
			}
			fresh[sum] = pageLoc{path, off, size}
			off += int64(size)
		}
		if off != st.Size() {
			panic("unexpected private pack tail")
		}
		must(f.Close())
	}
	if len(fresh) != len(s.index) {
		panic("reopen count changed")
	}
	for h, l := range fresh {
		if l != s.index[h] {
			panic("reopen changed offsets")
		}
	}
	s.index = fresh
}

func (s *shelf) verify(needed map[[32]byte]bool) (opens, spans, bytesOut int64) {
	count := 0
	for path, rows := range s.groups() {
		target := []indexedPage{}
		for _, r := range rows {
			if needed[r.sum] {
				target = append(target, r)
			}
		}
		if len(target) == 0 {
			continue
		}
		f, e := os.Open(path)
		must(e)
		opens++
		for i := 0; i < len(target); {
			j := i + 1
			for j < len(target) && target[j].loc.off-target[j-1].loc.off-int64(target[j-1].loc.n) <= 36 {
				j++
			}
			lo, last := target[i].loc.off, target[j-1].loc
			b := make([]byte, last.off+int64(last.n)-lo)
			_, e = f.ReadAt(b, lo)
			must(e)
			spans++
			bytesOut += int64(len(b))
			for _, q := range target[i:j] {
				rel := q.loc.off - lo
				digestPage(pageItem{q.sum, b[rel : rel+int64(q.loc.n)]})
				count++
			}
			i = j
		}
		must(f.Close())
	}
	if count != len(needed) {
		panic("proof did not check every live page")
	}
	return
}

func main() {
	if len(os.Args) < 2 {
		panic("provide release .tar.gz paths")
	}
	emit := json.NewEncoder(os.Stdout)
	for _, path := range os.Args[1:] {
		rows, e := readArchive(path)
		must(e)
		for _, shape := range []string{"scatter", "cluster"} {
			dir, e := os.MkdirTemp("", "zs-pages-packed-")
			must(e)
			func() {
				defer os.RemoveAll(dir)
				models := []*shelf{{dir: filepath.Join(dir, "loose"), index: map[[32]byte]pageLoc{}},
					{dir: filepath.Join(dir, "sealed"), cap: 128 << 10, index: map[[32]byte]pageLoc{}},
					{dir: filepath.Join(dir, "compact25"), cap: 128 << 10, compact: true, index: map[[32]byte]pageLoc{}}}
				for _, s := range models {
					must(os.Mkdir(s.dir, 0700))
				}
				history := []map[[32]byte]bool{}
				rev := make([]uint64, len(rows))
				rng := rand.New(rand.NewSource(785))
				var live map[[32]byte]bool
				for batch := 0; batch < 12; batch++ {
					n := max(1, len(rows)/100)
					if batch != 0 {
						if shape == "scatter" {
							for _, i := range rng.Perm(len(rows))[:n] {
								rev[i]++
							}
						}
						if shape == "cluster" {
							a := rng.Intn(len(rows) - n + 1)
							for i := a; i < a+n; i++ {
								rev[i]++
							}
						}
					}
					var seed [32]byte
					seed[31] = 1
					var order []pageItem
					next := map[[32]byte]bool{}
					tree := newMetadataTree(seed, func(sum [32]byte, body []byte) error {
						next[sum] = true
						order = append(order, pageItem{sum, bytes.Clone(body)})
						return nil
					})
					for i, r := range rows {
						must(tree.add([]byte(r.key), rowIdentity(r.key, r.size, rev[i])))
					}
					_, e := tree.finish()
					must(e)
					history = append(history, next)
					if len(history) > 3 {
						history = history[1:]
					}
					live = map[[32]byte]bool{}
					for _, h := range history {
						for k := range h {
							live[k] = true
						}
					}
					for _, s := range models {
						var newPages []pageItem
						for _, p := range order {
							if l, yes := s.index[p.sum]; yes {
								if !bytes.Equal(s.readOne(p.sum, l).body, p.body) {
									panic("shared page bytes differ")
								}
							} else {
								newPages = append(newPages, p)
							}
						}
						s.write(newPages, false)
						s.prune(live)
					}
				}
				for _, s := range models {
					s.reopen()
					var disk int64
					all, e := os.ReadDir(s.dir)
					must(e)
					for _, f := range all {
						disk += diskBytes(filepath.Join(s.dir, f.Name()))
					}
					for j, need := range []map[[32]byte]bool{history[len(history)-1], live} {
						opens, reads, wire := s.verify(need)
						must(emit.Encode(map[string]any{"corpus": filepath.Base(path), "shape": shape, "scan": []string{"latest", "union"}[j],
							"policy": filepath.Base(s.dir), "live_pages": len(need), "verified_all": true, "opens": opens, "read_spans": reads,
							"read_bytes": wire, "allocated_bytes": disk, "written_bytes": s.written, "rewritten_bytes": s.rewritten, "file_syncs": s.fsyncs}))
					}
				}
			}()
		}
	}
}
