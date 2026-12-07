package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

type ma385Catalog struct{ Pack, Root string }
type ma385Request struct{ Old, New ma385Catalog }

func ma385Read(dir string, c ma385Catalog) error {
	path := filepath.Join(dir, "packs", c.Pack+".pack")
	pi, rows, e := loadPackFile(path)
	if e != nil {
		return e
	}
	pi.path = path
	st := &packState{packs: []packInfo{pi}}
	loc := map[[32]byte]packLoc{}
	for _, r := range rows {
		loc[r.sha] = packLoc{off: r.off, stored: r.stored, logical: r.logical, codec: r.codec, pack: 0}
	}
	root, e := decodeHexSHA256(c.Root)
	if e != nil {
		return e
	}
	var handles packHandles
	defer handles.close()
	at := 0
	n, _, e := walkMetadataTree(root, func(h [32]byte) ([]byte, error) {
		l, ok := loc[h]
		if !ok {
			return nil, os.ErrNotExist
		}
		return st.readPackedH(h, l, &handles)
	}, func(k []byte, v *objectEntry) error {
		if !bytes.Equal(k, []byte(fmt.Sprintf("tree/%06d", at))) || v.size != int64(at)<<10 {
			return fmt.Errorf("unexpected row %d", at)
		}
		at++
		return nil
	})
	if e != nil {
		return e
	}
	if n != 2048 || at != 2048 {
		return fmt.Errorf("partial witness %d/%d", n, at)
	}
	return nil
}

func ma385ReadCatalog(dir string) (c ma385Catalog, err error) {
	raw, err := os.ReadFile(filepath.Join(dir, "catalog.json"))
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(raw, &c)
}

func ma385Fixture(t *testing.T) (string, ma385Request) {
	t.Helper()
	dir := t.TempDir()
	for _, n := range []string{"packs", "stages", "retained"} {
		if e := os.Mkdir(filepath.Join(dir, n), 0700); e != nil {
			t.Fatal(e)
		}
	}
	st, e := OpenStore(filepath.Join(dir, "isolated"))
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	seed := sha256.Sum256([]byte("page publication witness"))
	pages := map[[32]byte][]byte{}
	b := newMetadataTree(seed, func(id [32]byte, v []byte) error { pages[id] = bytes.Clone(v); return nil })
	ord := make([][32]byte, 0)
	for i := 0; i < 2048; i++ {
		key := fmt.Sprintf("tree/%06d", i)
		val := objectEntry{manifestUUID: "00000000-0000-7000-8000-000000000385", manifestSHA256: sha256.Sum256([]byte(key)), size: int64(i) << 10, contentType: "text/plain"}
		if e = b.add([]byte(key), &val); e != nil {
			t.Fatal(e)
		}
	}
	root, e := b.finish()
	if e != nil {
		t.Fatal(e)
	}
	for h := range pages {
		ord = append(ord, h)
	}
	slices.SortFunc(ord, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	seal := func(to string) ma385Catalog {
		pb, e := st.newPackBuilder(tierHot, nil, len(ord))
		if e != nil {
			t.Fatal(e)
		}
		for _, h := range ord {
			v := pages[h]
			pb.addEncoded(h, len(v), v, packCodecRaw)
		}
		tmp, _, e := pb.Finish()
		if e != nil {
			t.Fatal(e)
		}
		id := hex.EncodeToString(pb.sum[:])
		e = os.Rename(tmp, filepath.Join(dir, to, id+".pack"))
		if e != nil {
			t.Fatal(e)
		}
		return ma385Catalog{id, hex.EncodeToString(root.sum[:])}
	}
	old := seal("packs")
	if e := syncDir(filepath.Join(dir, "packs")); e != nil {
		t.Fatal(e)
	}
	slices.Reverse(ord)
	new := seal("stages")
	if old.Pack == new.Pack {
		t.Fatal("fixture did not produce two physical packs")
	}
	req := ma385Request{old, new}
	raw, e := json.Marshal(req)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, "request.json"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	raw, e = json.Marshal(old)
	if e != nil {
		t.Fatal(e)
	}
	if e = writeFileDurable(filepath.Join(dir, "stages"), filepath.Join(dir, "catalog.json"), raw); e != nil {
		t.Fatal(e)
	}
	if e = syncDir(dir); e != nil {
		t.Fatal(e)
	}
	if e = ma385Read(dir, old); e != nil {
		t.Fatal(e)
	}
	return dir, req
}

func TestMA385PublishChild(t *testing.T) {
	dir := os.Getenv("MA385_CHILD")
	if dir == "" {
		t.Skip("subprocess helper")
	}
	stage := os.Getenv("MA385_STAGE")
	trip := func(k string) {
		if stage == k {
			os.Exit(73)
		}
	}
	var req ma385Request
	raw, e := os.ReadFile(filepath.Join(dir, "request.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &req); e != nil {
		t.Fatal(e)
	}
	north := filepath.Join(dir, "packs")
	old := filepath.Join(north, req.Old.Pack+".pack")
	updated := filepath.Join(north, req.New.Pack+".pack")
	if stage != "retire-only" {
		f, e := os.Open(filepath.Join(dir, "stages", req.New.Pack+".pack"))
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Sync(); e != nil {
			t.Fatal(e)
		}
		f.Close()
		trip("pack-sync")
		if e = os.Rename(filepath.Join(dir, "stages", req.New.Pack+".pack"), updated); e != nil {
			t.Fatal(e)
		}
		trip("pack-rename")
		if e = syncDir(north); e != nil {
			t.Fatal(e)
		}
		trip("pack-dir")
		if e = syncDir(filepath.Join(dir, "stages")); e != nil {
			t.Fatal(e)
		}
		trip("pack-source-dir")
		if e = ma385Read(dir, req.New); e != nil {
			if stage == "bad-staged" {
				os.Exit(75)
			}
			t.Fatal(e)
		}
		raw, e = json.Marshal(req.New)
		if e != nil {
			t.Fatal(e)
		}
		temp := filepath.Join(dir, "stages", "catalog.next")
		f, e = os.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(raw); e != nil {
			t.Fatal(e)
		}
		trip("catalog-write")
		if e = f.Sync(); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		trip("catalog-sync")
		if e = os.Rename(temp, filepath.Join(dir, "catalog.json")); e != nil {
			t.Fatal(e)
		}
		trip("catalog-rename")
		if e = syncDir(dir); e != nil {
			t.Fatal(e)
		}
		trip("catalog-dir")
		if e = syncDir(filepath.Join(dir, "stages")); e != nil {
			t.Fatal(e)
		}
		trip("catalog-source-dir")
	}
	active, e := ma385ReadCatalog(dir)
	if e != nil || active != req.New {
		t.Fatal("retirement without exact replacement catalog", active, e)
	}
	f, e := os.OpenFile(filepath.Join(dir, "readers.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		if errors.Is(e, syscall.EWOULDBLOCK) {
			os.Exit(74)
		}
		t.Fatal(e)
	}
	trip("lease")
	if e = os.Rename(old, filepath.Join(dir, "retained", req.Old.Pack+".pack")); e != nil {
		t.Fatal(e)
	}
	trip("old-rename")
	if e = syncDir(north); e != nil {
		t.Fatal(e)
	}
	if e = syncDir(filepath.Join(dir, "retained")); e != nil {
		t.Fatal(e)
	}
	trip("old-dir")
}

func ma385Child(t *testing.T, dir, stage string, wantCode int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run", "^TestMA385PublishChild$")
	cmd.Env = append(os.Environ(), "MA385_CHILD="+dir, "MA385_STAGE="+stage)
	out, e := cmd.CombinedOutput()
	if wantCode == 0 && e == nil {
		return
	}
	var ex *exec.ExitError
	if !errors.As(e, &ex) || ex.ExitCode() != wantCode {
		t.Fatal(stage, wantCode, e, string(out))
	}
}

func TestMA385MetadataPackFences(t *testing.T) {
	for _, stage := range []string{"pack-sync", "pack-rename", "pack-dir", "pack-source-dir", "catalog-write", "catalog-sync", "catalog-rename", "catalog-dir", "catalog-source-dir", "lease", "old-rename", "old-dir"} {
		t.Run(stage, func(t *testing.T) {
			dir, req := ma385Fixture(t)
			ma385Child(t, dir, stage, 73)
			c, e := ma385ReadCatalog(dir)
			if e != nil || c != req.Old && c != req.New {
				t.Fatal(c, e)
			}
			if e = ma385Read(dir, c); e != nil {
				t.Fatal("reopened active generation", e)
			}
			t.Logf("process_exit=%s replacement_visible=%t retained_rows=2048", stage, c == req.New)
		})
	}
	t.Run("legacy-lease", func(t *testing.T) {
		dir, req := ma385Fixture(t)
		lock, e := os.OpenFile(filepath.Join(dir, "readers.lock"), os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_SH); e != nil {
			t.Fatal(e)
		}
		ma385Child(t, dir, "ordinary", 74)
		c, e := ma385ReadCatalog(dir)
		if e != nil || c != req.New {
			t.Fatal(c, e)
		}
		if e = ma385Read(dir, req.Old); e != nil {
			t.Fatal("old reader lost live pack", e)
		}
		if e = lock.Close(); e != nil {
			t.Fatal(e)
		}
		ma385Child(t, dir, "retire-only", 0)
		if e = ma385Read(dir, c); e != nil {
			t.Fatal(e)
		}
		if _, e = os.Stat(filepath.Join(dir, "retained", req.Old.Pack+".pack")); e != nil {
			t.Fatal(e)
		}
	})
	t.Run("bad-staged", func(t *testing.T) {
		dir, req := ma385Fixture(t)
		// Disposable fixture corruption: a short replacement must not advance its catalog.
		if e := os.Truncate(filepath.Join(dir, "stages", req.New.Pack+".pack"), packHeaderSize); e != nil {
			t.Fatal(e)
		}
		ma385Child(t, dir, "bad-staged", 75)
		c, e := ma385ReadCatalog(dir)
		if e != nil || c != req.Old {
			t.Fatal(c, e)
		}
		if e = ma385Read(dir, c); e != nil {
			t.Fatal(e)
		}
	})
}
