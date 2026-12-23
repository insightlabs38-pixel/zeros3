package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// df151TreeModel reads a generation of a file tree: path to content.
func df151TreeModel(t *testing.T, r *FileTreeReader) map[string]string {
	t.Helper()
	out := map[string]string{}
	mustOK(t, r.Walk("", func(i FileTreeInfo) error {
		if i.Type != 0 {
			return nil
		}
		f, err := r.openInfo(i)
		if err != nil {
			return err
		}
		b, err := io.ReadAll(io.NewSectionReader(f, 0, i.Size))
		out[i.Path] = string(b)
		return err
	}))
	return out
}

// TestDF151GroupLifecycle: objects, a file tree and a volume with an online writer share one served store. Views
// pinned at the start stay exact through overwrites, commits, deletions, retention, gc and repacking; their roots
// cannot be deleted meanwhile. The server then exports every root, and with the store gone the bundles alone
// give every pinned and every later state, in place and imported into another store.
func TestDF151GroupLifecycle(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	s := b4OpenMaint(t, src)
	rng := rand.New(rand.NewPCG(151, 20))
	noise := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		return b
	}
	mustOK(t, s.CreateBucket("b"))
	files := map[string]string{}
	for i := range 12 {
		files[fmt.Sprintf("d%d/f%02d", i%3, i)] = string(noise(1 + rng.IntN(400_000)))
	}
	image := append(noise(1<<20), make([]byte, 3<<20)...)
	put := func(k string, b []byte) {
		_, err := s.PutObject("b", k, b, "text/x", nil)
		mustOK(t, err)
	}
	for k, v := range files {
		put(k, []byte(v))
	}
	put("image", image)
	objs1 := maps.Clone(files)
	objs1["image"] = string(image)
	host := filepath.Join(dir, "host")
	for k, v := range files {
		mustOK(t, os.MkdirAll(filepath.Dir(filepath.Join(host, k)), 0o755))
		mustOK(t, os.WriteFile(filepath.Join(host, k), []byte(v), 0o644))
	}
	w, err := s.fileTreeNew()
	mustOK(t, err)
	_, err = w.SyncDir(host, "", FileTreeSyncOptions{})
	mustOK(t, err)
	t1, err := w.Commit()
	mustOK(t, err)
	if os.Getenv("ZEROS3_G1_RETIRE_ALL") != "1" { // there the objects' own form is not chunks
		if st := w.LastCommit(); st.BlocksNew > 0 {
			t.Fatalf("the tree stored %d chunks that the objects already had", st.BlocksNew)
		}
	}
	v1, err := s.VolumeImport(bytes.NewReader(image), int64(len(image)), VolumeGeometry{})
	mustOK(t, err)

	// Pin what is there now.
	id1 := df140Snap(t, s, "b")
	sv, err := s.SnapshotOpenView(id1)
	mustOK(t, err)
	tr, err := s.FileTreeOpenReader(t1.Tree, t1.Gen)
	mustOK(t, err)
	vr, err := s.VolumeOpenReader(v1.Volume, v1.Gen)
	mustOK(t, err)
	pinned := func(when string) {
		t.Helper()
		for i := range sv.d.Entries {
			f, err := sv.open(&sv.d.Entries[i])
			mustOK(t, err)
			b, err := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
			if err != nil || string(b) != objs1[f.Key] {
				t.Fatalf("%s: object %s of the pinned snapshot: %v", when, f.Key, err)
			}
		}
		if !maps.Equal(df151TreeModel(t, tr), files) {
			t.Fatalf("%s: the pinned tree differs", when)
		}
		b := make([]byte, len(image))
		if _, err := vr.ReadAt(b, 0); err != nil && err != io.EOF || !bytes.Equal(b, image) {
			t.Fatalf("%s: the pinned volume differs: %v", when, err)
		}
	}

	// Change everything, with maintenance passes in between.
	files2, image2 := maps.Clone(files), slices.Clone(image)
	sess, err := s.VolumeOpenSession(v1.Volume, 0, [16]byte{1})
	mustOK(t, err)
	opt := b4Opts()
	names := slices.Sorted(maps.Keys(files))
	for round := range 4 {
		for range 3 {
			k := names[rng.IntN(len(names))]
			b := noise(1 + rng.IntN(300_000))
			files2[k] = string(b)
			put(k, b)
			f, err := w.OpenFile(k, os.O_RDWR|os.O_TRUNC, 0)
			mustOK(t, err)
			_, err = f.WriteAt(b, 0)
			mustOK(t, err)
			mustOK(t, f.Close())
			p, off := noise(1+rng.IntN(200_000)), rng.IntN(3<<20)
			_, err = sess.WriteAt(p, int64(off))
			mustOK(t, err)
			copy(image2[off:], p)
		}
		_, err = w.Commit()
		mustOK(t, err)
		if round%2 == 0 {
			mustOK(t, sess.Flush())
		} else {
			_, _, err = sess.Publish()
			mustOK(t, err)
		}
		if round == 1 { // what only the pins name now
			mustOK(t, s.DeleteObject("b", "image"))
			zero := 0
			plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&plan))
			if err := s.deleteSnapshot(id1); !errors.Is(err, errSnapshotBusy) {
				t.Fatalf("a pinned snapshot: %v", err)
			}
			if err := s.VolumeDeleteGeneration(v1.Volume, v1.Gen); !errors.Is(err, errVolumeBusy) {
				t.Fatalf("a pinned volume generation: %v", err)
			}
			if err := s.FileTreeDeleteGeneration(t1.Tree, t1.Gen); !errors.Is(err, errVolumeBusy) {
				t.Fatalf("a pinned tree generation: %v", err)
			}
		}
		_, err = s.maintainOnline(context.Background(), opt)
		mustOK(t, err)
		pinned(fmt.Sprintf("round %d", round))
	}
	t2 := w.Head()
	mustOK(t, w.Close())
	v2, _, err := sess.Publish()
	mustOK(t, err)
	_, err = sess.WriteAt([]byte("only flushed"), 0)
	mustOK(t, err)
	mustOK(t, sess.Flush())
	id2 := df140Snap(t, s, "b")
	objs2 := maps.Clone(files2)

	// Export all of it from the running server.
	creds := Credentials{AccessKeyID: "a", SecretAccessKey: "s"}
	ts := httptest.NewServer(NewServer(s, creds, defaultRegion))
	cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: defaultRegion, HTTPClient: ts.Client()}
	var bundles []string
	get := func(q string) {
		t.Helper()
		v, err := url.ParseQuery(q + "&format=bundle")
		mustOK(t, err)
		name := filepath.Join(dir, fmt.Sprintf("%d.bundle", len(bundles)))
		if _, err := fetchBundle(cfg, v, name); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		bundles = append(bundles, name)
	}
	get("snapshot=" + id1)
	get("snapshot=" + id2 + "&base=" + id1 + "&changes_only=1")
	get(fmt.Sprintf("tree=%s&gen=%d", t1.Tree, t1.Gen))
	get(fmt.Sprintf("tree=%s&gen=%d&base=%d", t1.Tree, t2.Gen, t1.Gen))
	get(fmt.Sprintf("volume=%s&gen=%d", v1.Volume, v1.Gen))
	get(fmt.Sprintf("volume=%s&gen=%d&base=%d", v1.Volume, v2.Gen, v1.Gen))
	for q, code := range map[string]string{"volume=" + newUUIDv7(): "NoSuchVolume", "tree=" + newUUIDv7(): "NoSuchTree",
		"tree=" + t1.Tree + "&gen=x": "InvalidArgument", "volume=" + v1.Volume + "&base=99": "InternalError"} {
		v, _ := url.ParseQuery(q + "&format=bundle")
		if _, err := openExport(cfg, v); err == nil || !strings.Contains(err.Error(), code) {
			t.Fatalf("%s: %v", q, err)
		}
	}
	for q, check := range map[string]func(out string){
		"tree=" + t1.Tree + "&path=d1": func(out string) {
			want := map[string]string{}
			for k, v := range files2 {
				if rel, ok := strings.CutPrefix(k, "d1/"); ok {
					want[rel] = v
				}
			}
			df151Same(t, "tar of a directory of the tree", df151Tree(t, out), want)
		},
		fmt.Sprintf("volume=%s&gen=%d", v1.Volume, v2.Gen): func(out string) {
			b, err := os.ReadFile(filepath.Join(out, fmt.Sprintf("%s-%d.raw", v1.Volume, v2.Gen)))
			if err != nil || !bytes.Equal(b, image2) {
				t.Fatalf("tar of the volume: %v", err)
			}
		},
	} {
		v, _ := url.ParseQuery(q + "&format=tar")
		body, err := openExport(cfg, v)
		mustOK(t, err)
		out := t.TempDir()
		cmd := exec.Command("tar", "-xf", "-", "-C", out)
		cmd.Stdin = body
		msg, err := cmd.CombinedOutput()
		if err != nil || len(msg) > 0 {
			t.Fatalf("tar: %v: %s", err, msg)
		}
		body.Close()
		check(out)
	}
	pinned("after the exports")
	ts.Close()
	mustOK(t, sv.Close())
	mustOK(t, tr.Close())
	mustOK(t, vr.Close())
	mustOK(t, sess.Close())
	mustOK(t, s.deleteSnapshot(id1))
	mustOK(t, s.VolumeDeleteGeneration(v1.Volume, v1.Gen))
	mustOK(t, s.FileTreeDeleteGeneration(t1.Tree, t1.Gen))
	for range 2 {
		_, err = s.maintainOnline(context.Background(), opt)
		mustOK(t, err)
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify after the pins went: %v %+v", err, res)
	}
	mustOK(t, s.Close())
	mustOK(t, os.RemoveAll(src))

	check := func(what string, s *Store) {
		t.Helper()
		for id, want := range map[string]map[string]string{id1: objs1, id2: objs2} {
			out := filepath.Join(t.TempDir(), "o")
			_, err := s.SnapshotExport(id, out, SnapshotExportOptions{})
			mustOK(t, err)
			got := df140ViewRestore(t, out)
			if len(got) != len(want) {
				t.Fatalf("%s: %d objects, want %d", what, len(got), len(want))
			}
			for k, v := range want {
				if string(got[k]) != v {
					t.Fatalf("%s: %s differs", what, k)
				}
			}
		}
		for gen, want := range map[uint64]map[string]string{t1.Gen: files, t2.Gen: files2} {
			r, err := s.FileTreeOpenReader(t1.Tree, gen)
			mustOK(t, err)
			mustOK(t, r.Check())
			if !maps.Equal(df151TreeModel(t, r), want) {
				t.Fatalf("%s: tree generation %d differs", what, gen)
			}
			mustOK(t, r.Close())
		}
		for gen, want := range map[uint64][]byte{v1.Gen: image, v2.Gen: image2} {
			sum, _, err := s.VolumeDigest(v1.Volume, gen)
			if err != nil || sum != sha256.Sum256(want) {
				t.Fatalf("%s: volume generation %d differs: %v", what, gen, err)
			}
		}
	}
	v, err := openBundles([]string{bundles[5], bundles[1], bundles[3], bundles[0], bundles[4], bundles[2]}, true)
	mustOK(t, err)
	check("in place", v)
	mustOK(t, closeBundles(v))
	d := OpenStoreT(t, filepath.Join(dir, "replica"))
	for i, name := range bundles {
		f, err := os.Open(name)
		mustOK(t, err)
		switch i {
		case 0:
			_, err = d.importBundle(f)
		case 1:
			_, err = d.importDeltaBundle(f)
		case 2, 3:
			_, err = d.FileTreeBundleImport(f, false)
		default:
			_, err = d.VolumeBundleImport(f, false)
		}
		mustOK(t, err)
		f.Close()
	}
	check("imported", d)
	if res, err := d.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify the replica: %v %+v", err, res)
	}
}
