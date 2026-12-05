package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Only disposable CAS records; no namespace or representation publication.
func l44BuildNative(t testing.TB, x m71Case, rep []byte, extra [][]byte) (*Store, [32]byte, string) {
	t.Helper()
	root := t.TempDir()
	store, e := OpenStore(root)
	m71OK(t, e)
	b, e := store.newPackBuilder(tierHot, newCompressor(true), len(x.call.Rep.Members)+len(extra)+1)
	m71OK(t, e)
	defer b.Abort()
	seen := map[[32]byte]bool{}
	add := func(p []byte) [32]byte {
		id := sha256.Sum256(p)
		if !seen[id] {
			b.Add(id, p)
			seen[id] = true
		}
		return id
	}
	for _, m := range x.call.Rep.Members {
		if id := add(x.store.p[m.SHA]); id != m.SHA {
			t.Fatal("native member identity changed")
		}
	}
	for _, p := range extra {
		add(p)
	}
	id := add(rep)
	path, entries, e := b.Finish()
	m71OK(t, e)
	_, e = store.publishPack(tierHot, path, entries)
	m71OK(t, e)
	return store, id, root
}

func l44Stage(t testing.TB, x m71Case, rep []byte, extra [][]byte) (int64, int64, int64, int) {
	t.Helper()
	store, id, root := l44BuildNative(t, x, rep, extra)
	v, e := store.casRead(id)
	m71OK(t, e)
	if !bytes.Equal(v, rep) {
		t.Fatal("pack readback not exact")
	}
	m71OK(t, store.Close())
	var packLogical, packAllocated, total int64
	var packs int
	m71OK(t, filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		alloc := info.Sys().(*syscall.Stat_t).Blocks * 512
		total += alloc
		if strings.HasSuffix(path, packFileSuffix) {
			packLogical += info.Size()
			packAllocated += alloc
			packs++
		}
		return nil
	}))
	if packs == 0 {
		t.Fatal("no real packs in native CAS test")
	}
	return packLogical, packAllocated, total, packs
}

func TestLR44NativePack(t *testing.T) {
	for _, name := range []string{"few", "medium", "exact", "relative", "gofmt", "go-source"} {
		t.Run(name, func(t *testing.T) {
			x := l44Case(t, name)
			for _, form := range []string{"stock", "packed", "packed/z", "dictionary", "json64/z"} {
				wire := x.call.Rep.Recipe
				if form != "stock" {
					var e error
					format, _, _ := strings.Cut(form, "/")
					wire, _, e = l44Encode(x.plan, format, strings.HasSuffix(form, "/z"))
					m71OK(t, e)
				}
				tmp := *x.call.Rep
				tmp.Recipe = wire
				rep, e := tmp.marshal()
				m71OK(t, e)
				if len(rep) > repDirectMax {
					t.Logf("%s too large for direct record: %d", form, len(rep))
					continue
				}
				pl, pa, a, pc := l44Stage(t, x, rep, nil)
				l44Log(t, map[string]any{"type": "native-pack", "name": name, "form": form, "pack_logical_B": pl, "pack_allocated_B": pa, "store_allocated_B": a, "packs": pc})
			}
		})
	}
}

func TestLR44PagePacks(t *testing.T) {
	for _, name := range []string{"medium", "gofmt", "go-source"} {
		t.Run(name, func(t *testing.T) {
			x := l44Case(t, name)
			for _, n := range []int{16, 64, 256} {
				d := l44BuildPaged(x.plan, n)
				_, refs, e := l44OpenDir(d.dir, d.root)
				m71OK(t, e)
				r := *x.call.Rep
				r.Members = append([]repMember(nil), r.Members...)
				r.Recipe = d.dir
				records := make([][]byte, 0, len(refs))
				for _, p := range refs {
					r.Members = append(r.Members, repMember{Role: repStored, SHA: p.id, Size: int64(p.size)})
					records = append(records, d.blocks[p.id])
				}
				rep, e := r.marshal()
				m71OK(t, e)
				pl, pa, a, pc := l44Stage(t, x, rep, records)
				l44Log(t, map[string]any{"type": "page-pack", "name": name, "group": n, "pages": len(refs), "pack_logical_B": pl, "pack_allocated_B": pa, "store_allocated_B": a, "packs": pc})
			}
		})
	}
}

func BenchmarkLR44NativeColdPlan(b *testing.B) {
	for _, name := range []string{"medium", "exact", "gofmt", "go-source"} {
		b.Run(name, func(b *testing.B) {
			x := l44Case(b, name)
			for _, form := range []string{"stock", "packed", "packed/z"} {
				b.Run(form, func(b *testing.B) {
					r := *x.call.Rep
					parse := parseDeflateTranslate
					if form != "stock" {
						wire, _, e := l44Encode(x.plan, "packed", form == "packed/z")
						m71OK(b, e)
						r.Recipe = wire
						parse = l44Decode
					}
					body, e := r.marshal()
					m71OK(b, e)
					if len(body) > repDirectMax {
						b.Skip("whole representation beyond direct pack record")
					}
					store, id, _ := l44BuildNative(b, x, body, nil)
					b.Cleanup(func() { store.Close() })
					a := len(x.target)/2 + 307
					b.ReportAllocs()
					for b.Loop() {
						retrieved, e := store.casRead(id)
						m71OK(b, e)
						if sha256.Sum256(retrieved) != id {
							b.Fatal("native pack body hash mismatch")
						}
						v, e := unmarshalRep(retrieved, repProdLimits)
						m71OK(b, e)
						p, e := parse(v.Recipe)
						m71OK(b, e)
						out, _, e := p.read(a, 128, len(v.Recipe), store.casRead)
						m71OK(b, e)
						if !bytes.Equal(out, x.target[a:a+128]) {
							b.Fatal("native cold read differs")
						}
					}
				})
			}
		})
	}
}
