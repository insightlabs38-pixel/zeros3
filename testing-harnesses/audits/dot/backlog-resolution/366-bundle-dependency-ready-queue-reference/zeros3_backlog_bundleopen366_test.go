package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type b366Key struct {
	kind, id string
	gen      uint64
	commit   [32]byte
}

func b366Dependency(b *bundleFile, magic string) (b366Key, error) {
	switch magic {
	case deltaMagic:
		hdr := make([]byte, deltaHeaderSize)
		if _, e := b.f.ReadAt(hdr, 0); e != nil {
			return b366Key{}, e
		}
		h, e := parseDeltaHeader(hdr)
		if e != nil {
			return b366Key{}, e
		}
		return b366Key{kind: "snapshot", id: h.baseID, commit: h.baseSHA}, nil
	case volBundleMagic, ftBundleMagic:
		h, raw, e := openRootBundle(io.NewSectionReader(b.f, 0, math.MaxInt64), magic)
		if e != nil {
			return b366Key{}, e
		}
		if magic == volBundleMagic {
			r, e := parseVolumeRoot(raw)
			if e != nil {
				return b366Key{}, e
			}
			return b366Key{kind: magic, id: r.Volume, gen: h.baseGen, commit: h.baseCommit}, nil
		}
		r, e := parseFileTreeRoot(raw)
		if e != nil {
			return b366Key{}, e
		}
		return b366Key{kind: magic, id: r.Tree, gen: h.baseGen, commit: h.baseCommit}, nil
	}
	return b366Key{}, fmt.Errorf("not a native delta dependency")
}
func b366RootKey(root any) (b366Key, error) {
	switch r := root.(type) {
	case *bundleSnap:
		return b366Key{kind: "snapshot", id: r.d.SnapshotID, commit: sha256.Sum256(r.frame)}, nil
	case *bundleRoot:
		kind := volBundleMagic
		if r.kind == fileTreeKind {
			kind = ftBundleMagic
		}
		return b366Key{kind: kind, id: r.id, gen: r.gen, commit: r.commit}, nil
	}
	return b366Key{}, fmt.Errorf("native root kind")
}

// Test-only ready queue. Native file ordering and every actual native add,
// full file hash and dependency commitment check remain unchanged. Wake earlier
// ordinals next pass; later ready ordinals in current pass, matching successful
// operation order of the native stable scan while avoiding repeated refusals.
func b366Open(names []string, verify bool) (_ *Store, err error) {
	v := newBundleView()
	defer func() {
		if err != nil {
			v.close()
		}
	}()
	type pending struct {
		b     *bundleFile
		magic string
		root  any
	}
	all := make([]pending, 0, len(names))
	var ready []int
	for _, name := range names {
		f, e := os.Open(name)
		if e != nil {
			return nil, e
		}
		b := &bundleFile{f: f, name: name}
		v.files = append(v.files, b)
		magic := make([]byte, 8)
		if _, e = f.ReadAt(magic, 0); e != nil && e != io.EOF {
			return nil, e
		}
		ready = append(ready, len(all))
		all = append(all, pending{b: b, magic: string(magic)})
	}
	if len(all) == 0 {
		return nil, errors.New("no bundle files given")
	}
	if verify {
		if e := exportWorkers(len(v.files), func(i int, buf []byte) error { return v.files[i].checkSum(buf) }); e != nil {
			return nil, e
		}
	}
	waiting := map[b366Key][]int{}
	blocked := map[int]error{}
	for len(ready) > 0 {
		sort.Ints(ready)
		var next []int
		for len(ready) > 0 {
			i := ready[0]
			ready = ready[1:]
			p := &all[i]
			r, e := v.add(p.b, p.magic)
			if errors.Is(e, errBundleBase) {
				dep, de := b366Dependency(p.b, p.magic)
				if de != nil {
					return nil, de
				}
				blocked[i] = e
				waiting[dep] = append(waiting[dep], i)
				continue
			}
			if e != nil {
				return nil, fmt.Errorf("%s: %w", p.b.name, e)
			}
			p.root = r
			delete(blocked, i)
			k, e := b366RootKey(r)
			if e != nil {
				return nil, e
			}
			for _, j := range waiting[k] {
				if j > i {
					ready = append(ready, j)
				} else {
					next = append(next, j)
				}
			}
			delete(waiting, k)
			sort.Ints(ready)
		}
		ready = next
	}
	if len(blocked) > 0 {
		first, last := len(all), -1
		for i := range blocked {
			first = min(first, i)
			last = max(last, i)
		}
		return nil, fmt.Errorf("%s: %w", all[first].b.name, blocked[last])
	}
	v.last = all[len(all)-1].root
	v.scratch, err = os.MkdirTemp("", "zeros3-bundles-ready-reference-")
	if err != nil {
		return nil, err
	}
	s, e := OpenStore(v.scratch)
	if e != nil {
		return nil, e
	}
	s.bundles = v
	s.sharedOpen = true
	return s, nil
}
func TestBacklogBundleOpen366(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	for _, depth := range []int{16, 64, 128} {
		t.Run(fmt.Sprint(depth), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			body := bytes.Clone(raw[1<<20 : 2<<20])
			v, e := s.VolumeImport(bytes.NewReader(body), int64(len(body)), VolumeGeometry{Block: 4096, Fanout: 64})
			if e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			var paths []string
			var hashes [][32]byte
			var roots [][32]byte
			var gens []uint64
			export := func(v *VolumeRoot, prev uint64) {
				p := filepath.Join(dir, fmt.Sprintf("%04d.native", v.Gen))
				f, e := os.Create(p)
				if e != nil {
					t.Fatal(e)
				}
				_, e = s.VolumeBundleExport(v.Volume, v.Gen, prev, f)
				ce := f.Close()
				if e != nil || ce != nil {
					t.Fatal(e, ce)
				}
				paths = append(paths, p)
				hashes = append(hashes, sha256.Sum256(body))
				gens = append(gens, v.Gen)
				roots = append(roots, v.commit)
			}
			export(v, 0)
			for i := 0; i < depth; i++ {
				prev := v.Gen
				w, e := s.VolumeOpenWriter(v.Volume, prev)
				if e != nil {
					t.Fatal(e)
				}
				off := (i * 73 % (len(body) / 4096)) * 4096
				copy(body[off:off+4096], raw[6<<20+i*4096:6<<20+(i+1)*4096])
				if _, e = w.WriteAt(body[off:off+4096], int64(off)); e != nil {
					t.Fatal(e)
				}
				v, e = w.Commit()
				w.Close()
				if e != nil {
					t.Fatal(e)
				}
				export(v, prev)
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal("actual native full source proof", e, p.Issues)
			}
			for _, order := range []string{"forward", "reverse", "shuffled"} {
				names := append([]string(nil), paths...)
				if order == "reverse" {
					for i, j := 0, len(names)-1; i < j; i, j = i+1, j-1 {
						names[i], names[j] = names[j], names[i]
					}
				} else if order == "shuffled" {
					rand.New(rand.NewPCG(366, 1)).Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
				}
				var lastGen uint64
				for i, p := range paths {
					if p == names[len(names)-1] {
						lastGen = gens[i]
					}
				}
				for rot := 0; rot < 3; rot++ {
					for a := 0; a < 2; a++ {
						fast := (rot+a)%2 == 1
						at := time.Now()
						var x *Store
						if fast {
							x, e = b366Open(names, true)
						} else {
							x, e = openBundles(names, true)
						}
						wall := time.Since(at)
						if e != nil {
							t.Fatal("actual native dependency open", e)
						}
						b := x.bundles
						last, ok := b.last.(*bundleRoot)
						if !ok || last.gen != lastGen {
							t.Fatal("same original last root")
						}
						gg, e := x.VolumeGenerations(v.Volume)
						if e != nil || len(gg) != len(gens) {
							t.Fatal("exact all native generations", e)
						}
						for i, g := range gens {
							r := b.root(volumeKind, v.Volume, g)
							if r == nil || r.commit != roots[i] || gg[i] != g {
								t.Fatal("same native root commitments", g)
							}
						}
						for _, i := range []int{0, len(gens) / 4, len(gens) / 2, len(gens) - 1} {
							rd, e := x.VolumeOpenReader(v.Volume, gens[i])
							if e != nil {
								t.Fatal(e)
							}
							h := sha256.New()
							n, e := io.Copy(h, io.NewSectionReader(rd, 0, int64(len(body))))
							rd.Close()
							if e != nil || n != int64(len(body)) || !bytes.Equal(h.Sum(nil), hashes[i][:]) {
								t.Fatal("exact native in-place generation", i, e, n)
							}
						}
						t.Logf("files=%d order=%s rot=%d ready_queue=%v native_add_attempts=%d open_verify_wall=%s", len(names), order, rot, fast, b.backlogAdds366, wall)
						if e = closeBundles(x); e != nil {
							t.Fatal(e)
						}
					}
				}
			}
			// Valid delta without a base is refused by both paths.
			for _, fast := range []bool{false, true} {
				var x *Store
				if fast {
					x, e = b366Open(paths[1:], true)
				} else {
					x, e = openBundles(paths[1:], true)
				}
				if x != nil {
					closeBundles(x)
				}
				if !errors.Is(e, errBundleBase) {
					t.Fatal("exact missing base refusal", fast, e)
				}
			}
		})
	}
}
