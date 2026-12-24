package main

import (
	"bytes"
	"context"
	"io"
	mrand "math/rand"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// One application of all kinds: a disk whose states came from qemu images, with the image file kept beside them, a
// checkpoint group in two layouts and an ordered stream that is being written all the time. Captures of it go to a second
// server and into an archive. Then the first store is gone, and each part is read by its own reader from the second: the
// disk's state and the original image, a host directory that has the old layout and becomes the new one, and the stream,
// which verifies and is what had been appended up to some acknowledged line.
func TestDF179GroupLifecycle(t *testing.T) {
	rng := rand.New(rand.NewPCG(179, 176))
	ctx := context.Background()
	dirA, host := t.TempDir(), t.TempDir()
	a, err := openStoreWith(dirA, true, true, true)
	mustOK(t, err)
	b := df163Open(t, t.TempDir())
	ca, cb := df145Serve(t, a), df145Serve(t, b)
	mustOK(t, a.CreateBucket("b"))
	mustOK(t, b.CreateBucket("b"))

	dir, states := df176Fixture(t)
	image := filepath.Join(dir, "base.qcow2")
	img, err := imgCapture(imgRemote{volClient{ca}}, image, ImageCapture{Original: true, By: "test", Declared: []ImageDeclaration{{"", "filesystem"}}})
	mustOK(t, err)
	state := df162Make(rng)
	one, two := state.layout(t, host, 0), state.layout(t, host, 9)
	saved, err := a.CheckpointSave(one, "", 0, nil, false, false)
	mustOK(t, err)
	group := saved.Root.Tree

	lines := df177Lines(mrand.New(mrand.NewSource(179)), 12000)
	stream := func(cfg syncClientConfig, name string) *streamClient {
		c, err := newStreamClient(cfg, "s3://b/"+name)
		mustOK(t, err)
		return c
	}
	acked, wrote := make(chan int64, 1<<16), make(chan error, 1)
	ends := map[int64]bool{}
	go func() {
		cfg := df177Config()
		cfg.Acked = func(end int64) { acked <- end }
		_, err := stream(ca, "log").append(ctx, bytes.NewReader(lines), cfg)
		close(acked)
		wrote <- err
	}()
	for range 5 {
		ends[<-acked] = true
	}

	members := []CaptureMember{{Name: "disk", Kind: "volume", ID: img.Volume}, {Name: "image", Kind: "volume", ID: img.Originals[0].Volume},
		{Name: "model", Kind: "tree", ID: group}, {Name: "log", Kind: "snapshot", Bucket: "b", Prefix: "log"}}
	first := df179Take(t, a, "", members...)
	saved, err = a.CheckpointSave(two, group, 0, nil, false, false)
	mustOK(t, err)
	for range 5 {
		ends[<-acked] = true
	}
	second := df179Take(t, a, first.Series)
	if second.Members[0].Commitment != first.Members[0].Commitment || second.Members[0].Made || second.Members[2].Generation != saved.Root.Gen ||
		second.Members[3].Bytes <= first.Members[3].Bytes {
		t.Fatalf("%+v after %+v", second.Members, first.Members)
	}
	for end := range acked {
		ends[end] = true
	}
	mustOK(t, <-wrote)
	roots := []archiveRoot{}
	for _, c := range []*CaptureResult{first, second} {
		res, err := sendCapture(rootTransferConfig{Source: ca, Dest: cb, ID: c.Series, Generation: c.Generation, Workers: 3})
		mustOK(t, err)
		if res.Members[2].Bytes > 1<<20 && c == second { // the other layout is woven from the first
			t.Fatalf("%+v", res)
		}
		roots = append(roots, archiveRoot{Kind: "tree", ID: c.Series, Generation: c.Generation})
		for i := range c.Members {
			roots = append(roots, c.Members[i].root())
		}
	}
	arc := filepath.Join(host, "app.tar")
	mustOK(t, writeStream(arc, func(w io.Writer) error {
		_, err := writeArchive(a, nil, roots, w, archiveOptions{codec: archGzip})
		return err
	}))
	mustOK(t, a.Close())
	mustOK(t, os.RemoveAll(dirA))
	got, err := b.CaptureVerify(second.Series, 0)
	mustOK(t, err)
	if got.Commitment != second.Commitment || len(got.Missing) > 0 {
		t.Fatalf("%+v", got)
	}

	// The disk's state still says what it is, and the image comes back byte for byte.
	from := imgRemote{volClient{cb}}
	raw := filepath.Join(host, "disk.raw")
	_, err = imgRestore(from, img.Volume, raw, ImageRestore{})
	mustOK(t, err)
	x, err := os.ReadFile(raw)
	mustOK(t, err)
	if df176Sum(x) != states["base:"] {
		t.Fatal("the disk's state differs from what qemu read")
	}
	back := filepath.Join(host, "back.qcow2")
	_, err = imgRestore(from, img.Originals[0].Volume, back, ImageRestore{Original: true})
	mustOK(t, err)
	x, err = os.ReadFile(back)
	mustOK(t, err)
	if y, err := os.ReadFile(image); err != nil || !bytes.Equal(x, y) {
		t.Fatalf("the image file differs: %v", err)
	}

	// The stream, put back into a bucket: some acknowledged state, verified by its own index.
	dest := cb
	dest.Bucket = "b"
	for i, c := range []*CaptureResult{first, second} {
		name := []string{"was", "now"}[i]
		res, err := restoreNamespace(restoreNamespaceConfig{Snapshot: cb, SnapshotID: c.Members[3].ID, Dest: dest, DestPrefix: name})
		if err != nil || len(res.Failures) > 0 {
			t.Fatalf("%+v %v", res, err)
		}
		v, err := stream(cb, name).verify(ctx, false)
		mustOK(t, err)
		if len(v.Problems) > 0 || !ends[v.Bytes] {
			t.Fatalf("a stream of %d bytes, which is no acknowledged end: %+v", v.Bytes, v)
		}
		var all bytes.Buffer
		if mustOK(t, stream(cb, name).read(ctx, &all, StreamQuery{})); !bytes.Equal(all.Bytes(), lines[:v.Bytes]) {
			t.Fatal("the stream is not what was appended first")
		}
		for _, q := range df177Queries(mrand.New(mrand.NewSource(int64(i))), 6)[:12] {
			var out bytes.Buffer
			mustOK(t, stream(cb, name).read(ctx, &out, q))
			if want := df177Reference(lines[:v.Bytes], q.From, q.To, q.Series); !bytes.Equal(out.Bytes(), want) {
				t.Fatalf("%+v selects %d bytes, not %d", q, out.Len(), len(want))
			}
		}
	}

	// A host with the first layout becomes the second out of what it has, and the archive gives the same files.
	work := filepath.Join(host, "work")
	run := &df178Run{t: t, s: b, c: cb, online: true}
	run.ok(treeRestoreConfig{Tree: group, Gen: first.Members[2].Generation, Out: work})
	res := run.ok(treeRestoreConfig{Tree: group, Gen: second.Members[2].Generation, Out: work, Update: true, Delete: true})
	if res.Fetched > 1<<20 {
		t.Fatalf("%d bytes were fetched for another layout", res.Fetched)
	}
	df178Same(t, work, two, nil)
	view, err := openBundles([]string{arc}, false)
	mustOK(t, err)
	defer closeBundles(view)
	out := filepath.Join(host, "out")
	_, err = view.CaptureRestore(second.Series, 0, out, nil, false)
	mustOK(t, err)
	df178Same(t, filepath.Join(out, "model"), two, nil)
	if x, err = os.ReadFile(filepath.Join(out, "disk.img")); err != nil || df176Sum(x) != states["base:"] {
		t.Fatalf("the disk from the archive: %v", err)
	}
	df145Verify(t, b)
}
