package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"testing"
)

type ma386Root struct {
	Snapshot string
	Pack     ma385Catalog
}
type ma386Head struct {
	Epoch uint64
	Roots []ma386Root
}

var errMA386Stale = errors.New("prepared metadata catalog generation changed")

func ma386Lock(dir string, fn func() error) error {
	f, e := os.OpenFile(filepath.Join(dir, "catalog.writer"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); e != nil {
		return e
	}
	return fn()
}
func ma386Load(dir string) (x ma386Head, e error) {
	raw, e := os.ReadFile(filepath.Join(dir, "guarded-head.json"))
	if e != nil {
		return x, e
	}
	e = json.Unmarshal(raw, &x)
	return x, e
}
func ma386Save(dir string, x ma386Head) error {
	b, e := json.Marshal(x)
	if e != nil {
		return e
	}
	if e = writeFileDurable(filepath.Join(dir, "stages"), filepath.Join(dir, "guarded-head.json"), b); e != nil {
		return e
	}
	return syncDir(dir)
}
func ma386Prepare(dir string, x ma386Head) error {
	for _, r := range x.Roots {
		if e := ma385Read(dir, r.Pack); e != nil {
			return e
		}
	}
	return nil
}
func ma386Publish(dir string, expect, next ma386Head) error {
	if e := ma386Prepare(dir, next); e != nil {
		return e
	}
	return ma386Lock(dir, func() error {
		current, e := ma386Load(dir)
		if e != nil {
			return e
		}
		if current.Epoch != expect.Epoch || !slices.Equal(current.Roots, expect.Roots) {
			return errMA386Stale
		}
		if expect.Epoch == ^uint64(0) {
			return errors.New("generation exhausted")
		}
		next.Epoch = expect.Epoch + 1
		return ma386Save(dir, next)
	})
}

// A locator-only transaction is not authorized to change retained roots.
func ma386Repack(dir string, expect, next ma386Head) error {
	if len(next.Roots) != len(expect.Roots) {
		return errors.New("repack changed retained root set")
	}
	for i, previous := range expect.Roots {
		if previous.Snapshot != next.Roots[i].Snapshot || previous.Pack.Root != next.Roots[i].Pack.Root {
			return errors.New("repack changed retained root identity")
		}
	}
	return ma386Publish(dir, expect, next)
}

func ma386Stage(t *testing.T, dir string, c ma385Catalog) {
	t.Helper()
	n := c.Pack + ".pack"
	if e := os.Rename(filepath.Join(dir, "stages", n), filepath.Join(dir, "packs", n)); e != nil {
		t.Fatal(e)
	}
	if e := syncDir(filepath.Join(dir, "packs")); e != nil {
		t.Fatal(e)
	}
}
func ma386NewRoot(t *testing.T, dir string) ma385Catalog {
	t.Helper()
	st, e := OpenStore(filepath.Join(dir, "isolated"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	m := map[[32]byte][]byte{}
	seed := sha256.Sum256([]byte("page publication witness"))
	b := newMetadataTree(seed, func(h [32]byte, p []byte) error { m[h] = bytes.Clone(p); return nil })
	for i := range 2048 {
		k := fmt.Sprintf("tree/%06d", i)
		val := objectEntry{manifestUUID: "00000000-0000-7000-8000-000000000385", manifestSHA256: sha256.Sum256([]byte(k)), size: int64(i) << 10, contentType: "text/plain"}
		if i == 17 {
			val.etag = "live addition"
		}
		if e = b.add([]byte(k), &val); e != nil {
			t.Fatal(e)
		}
	}
	root, e := b.finish()
	if e != nil {
		t.Fatal(e)
	}
	pb, e := st.newPackBuilder(tierHot, nil, len(m))
	if e != nil {
		t.Fatal(e)
	}
	for h, v := range m {
		pb.addEncoded(h, len(v), v, packCodecRaw)
	}
	tmp, _, e := pb.Finish()
	if e != nil {
		t.Fatal(e)
	}
	id := hex.EncodeToString(pb.sum[:])
	if e = os.Rename(tmp, filepath.Join(dir, "packs", id+".pack")); e != nil {
		t.Fatal(e)
	}
	if e = syncDir(filepath.Join(dir, "packs")); e != nil {
		t.Fatal(e)
	}
	return ma385Catalog{id, hex.EncodeToString(root.sum[:])}
}

func TestMA386GenerationFence(t *testing.T) {
	for _, kind := range []string{"concurrent-publish", "new-root", "aba", "root-identity"} {
		t.Run(kind, func(t *testing.T) {
			dir, req := ma385Fixture(t)
			ma386Stage(t, dir, req.New)
			base := ma386Head{Epoch: 100, Roots: []ma386Root{{"old", req.Old}}}
			next := ma386Head{Roots: []ma386Root{{"old", req.New}}}
			if e := ma386Save(dir, base); e != nil {
				t.Fatal(e)
			}
			wantEpoch := uint64(101)
			switch kind {
			case "concurrent-publish":
				var wg sync.WaitGroup
				ch := make(chan error, 2)
				for range 2 {
					wg.Add(1)
					go func() { defer wg.Done(); ch <- ma386Repack(dir, base, next) }()
				}
				wg.Wait()
				close(ch)
				done, stale := 0, 0
				for e := range ch {
					if e == nil {
						done++
					} else if errors.Is(e, errMA386Stale) {
						stale++
					} else {
						t.Fatal(e)
					}
				}
				if done != 1 || stale != 1 {
					t.Fatal(done, stale)
				}
			case "new-root":
				add := ma386NewRoot(t, dir)
				if add.Root == req.Old.Root {
					t.Fatal("new root fixture was not distinct")
				}
				together := ma386Head{Roots: append(slices.Clone(base.Roots), ma386Root{"new", add})}
				if e := ma386Prepare(dir, next); e != nil {
					t.Fatal("preparation must finish successfully", e)
				}
				if e := ma386Publish(dir, base, together); e != nil {
					t.Fatal(e)
				}
				if e := ma386Repack(dir, base, next); !errors.Is(e, errMA386Stale) {
					t.Fatal("prepared stale replacement accepted", e)
				}
				current, e := ma386Load(dir)
				if e != nil || !slices.Equal(current.Roots, together.Roots) {
					t.Fatal(e, current)
				}
			case "root-identity":
				other := ma386NewRoot(t, dir)
				changed := ma386Head{Roots: []ma386Root{{"old", other}}}
				if e := ma386Repack(dir, base, changed); e == nil {
					t.Fatal("valid different root reused as a locator-only publication")
				}
				if e := ma386Repack(dir, base, ma386Head{}); e == nil {
					t.Fatal("locator-only operation dropped the retained root")
				}
				wantEpoch = 100
			case "aba":
				if e := ma386Repack(dir, base, next); e != nil {
					t.Fatal(e)
				}
				cur, e := ma386Load(dir)
				if e != nil {
					t.Fatal(e)
				}
				if e := ma386Publish(dir, cur, base); e != nil {
					t.Fatal(e)
				}
				wantEpoch = 102
				if e := ma386Repack(dir, base, next); !errors.Is(e, errMA386Stale) {
					t.Fatal("ABA accepted", e)
				}
			}
			cur, e := ma386Load(dir)
			if e != nil || cur.Epoch != wantEpoch {
				t.Fatal(cur, e)
			}
			if e := ma386Prepare(dir, cur); e != nil {
				t.Fatal("committed roots cannot be proved", e)
			}
			t.Logf("MA386 %s committed_epoch %d readable_roots %d", kind, cur.Epoch, len(cur.Roots))
		})
	}
}
