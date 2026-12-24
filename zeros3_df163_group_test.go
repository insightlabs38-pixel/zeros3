package main

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// One served store takes a disk written over NBD, a group of checkpoint files and a mounted tree at the same time. Its
// generations go to a second server while the first one's adapters still hold them, an object is composed from all
// three, and then the first store is gone: the second gives every byte back, to the checkpoint's own readers too.
func TestDF163GroupLifecycle(t *testing.T) {
	rng := rand.New(rand.NewPCG(163, 160))
	ctx := context.Background()
	dir, host := t.TempDir(), t.TempDir()
	a, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	b := df163Open(t, t.TempDir())
	ca, cb := df145Serve(t, a), df145Serve(t, b)
	mustOK(t, a.CreateBucket("b"))
	mustOK(t, b.CreateBucket("b"))
	send := func(k *rootKind, id string, gen uint64) RootTransferResult {
		t.Helper()
		chunks, size := df163Lack(t, a, b, k, id, gen)
		res, err := transferRoot(rootTransferConfig{Source: ca, Dest: cb, Kind: k, ID: id, Generation: gen, Workers: 4})
		mustOK(t, err)
		if res.Chunks != chunks || res.Bytes != size {
			t.Fatalf("sent %d chunks (%d bytes), the destination lacked %d (%d)", res.Chunks, res.Bytes, chunks, size)
		}
		return res
	}

	// A disk in use: the first client's state is a generation, a second one writes on.
	disk := make([]byte, 8<<20)
	vol := df160Volume(t, a, int64(len(disk)))
	sock, _, stopNBD := df160Serve(t, nbdStore{a}, true)
	write := func(k *df160Client, off, n int) {
		copy(disk[off:], df150Bytes(rng, n))
		k.ok(0, df160Write, uint64(off), uint32(n), disk[off:off+n])
	}
	k := df160Dial(t, sock).open(vol, true)
	write(k, 1<<20, 900_000)
	write(k, 5<<20+123, 70_001)
	k.ok(0, df160Flush, 0, 0, nil)
	k.close()
	var diskGen uint64
	df147Until(t, "publication of the disk", func() bool {
		g, err := a.VolumeGenerations(vol)
		mustOK(t, err)
		diskGen = g[len(g)-1]
		return diskGen > 1
	})
	frozen := bytes.Clone(disk)
	k = df160Dial(t, sock).open(vol, true)
	write(k, 0, 4096)

	// Two layouts of one state. The second is woven from the first, and a store that has none of it gets the state once.
	state := df162Make(rng)
	one, two := state.layout(t, host, 0), state.layout(t, host, 9)
	res, err := a.CheckpointSave(one, "", 0, nil, false, false)
	mustOK(t, err)
	group := res.Root.Tree
	first := send(fileTreeKind, group, 1)
	res, err = a.CheckpointSave(two, group, 0, nil, false, false)
	mustOK(t, err)
	if res.Root.Gen != 2 || df162Exact(t, a, group, 2, two) == 0 {
		t.Fatalf("nothing is woven: %+v", res)
	}
	if next := send(fileTreeKind, group, 2); next.Base != 1 || next.Bytes > first.Bytes/10 {
		t.Fatalf("the other layout took %d bytes after %d", next.Bytes, first.Bytes)
	}

	// The group mounted for writing: a part of a woven file copied inside the kernel's protocol keeps what it uses.
	m := df161Mount(t, a, "tree:"+group, MountOptions{Writable: true})
	var name string
	for _, e := range df163Woven(t, a, group, 2) {
		name = e
		break
	}
	src, err := os.ReadFile(filepath.Join(two, name))
	mustOK(t, err)
	from, n := int64(len(src)/3), int64(len(src)/2)
	sh, dh := df150Open(t, m.m.w, name), df150Open(t, m.m.w, "part")
	mustOK(t, dh.with(true, "copy", func() (err error) { n, err = m.m.w.copyRange(dh.f, sh.f, 0, from, n); return err }))
	mustOK(t, sh.Close())
	mustOK(t, dh.Close())
	send(volumeKind, vol, diskGen) // while the disk and the mount are in use
	if _, err := transferRoot(rootTransferConfig{Source: cb, Dest: ca, Kind: fileTreeKind, ID: group, Generation: 1, Workers: 1}); err == nil || !strings.Contains(err.Error(), "VolumeBusy") {
		t.Fatalf("a mounted tree took a generation: %v", err)
	}
	r, err := m.m.w.Commit()
	mustOK(t, err)
	mustOK(t, m.m.fs.close())
	if r.Gen != 3 || !r.woven {
		t.Fatalf("%+v", r)
	}
	send(fileTreeKind, group, 3)
	for _, s := range []*Store{a, b} {
		f, err := s.FileTreeOpenReader(group, 3)
		mustOK(t, err)
		mustOK(t, f.Check())
		got, w := df162Expand(t, f, "part")
		if !bytes.Equal(got, src[from:from+n]) || w == 0 {
			t.Fatalf("the copied part: %d bytes of %d, %d woven", len(got), n, w)
		}
		mustOK(t, f.Close())
		if have := s.formatSnapshot(); !slices.Contains(have.Features, ftWeaveFeature) {
			t.Fatalf("a store with woven extents does not say so: %v", have.Features)
		}
	}

	// One object out of the disk, the woven file and the mount's copy.
	l1, l2 := int64(200_000), int64(300_000)
	zero, first1, second := 0, 1, 2
	req := ComposeRequest{Bucket: "b", Key: "mix", Sources: []ComposeSource{{Volume: vol, Generation: diskGen}, {Tree: group, Generation: 2, Path: name}, {Tree: group, Path: "part"}},
		Ranges: []ComposeRange{{Source: &zero, Offset: 1<<20 - 50, Length: &l1}, {Source: &first1, Offset: 7, Length: &l2}, {Source: &second}}}
	want := slices.Concat(frozen[1<<20-50:][:l1], src[7:7+l2], src[from:from+n])
	for _, s := range []*Store{a, b} {
		_, err := s.Compose(ctx, req)
		mustOK(t, err)
		df163AsPut(t, s, "mix", want)
	}

	// The first store goes.
	k.close()
	stopNBD(ctx)
	mustOK(t, a.Close())
	mustOK(t, os.RemoveAll(dir))
	for range 2 {
		_, err := b.maintainOnline(ctx, MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20, Compress: true})
		mustOK(t, err)
	}
	if got := df149Read(t, b, vol, diskGen); !bytes.Equal(got, frozen) {
		t.Fatal("the disk differs")
	}
	df162Exact(t, b, group, 1, one)
	df162Exact(t, b, group, 2, two)
	c, err := b.CheckpointOpen(group, 2)
	mustOK(t, err)
	seen := 0
	for _, x := range c.Tensors() {
		i := slices.IndexFunc(state, func(y *df162Tensor) bool { return y.name == x.Name })
		var got bytes.Buffer
		mustOK(t, c.Write(&got, &x, nil, nil))
		if i < 0 || !bytes.Equal(got.Bytes(), state[i].data) {
			t.Fatalf("%s reads otherwise", x.Name)
		}
		seen++
	}
	mustOK(t, c.Close())
	if seen != len(state) {
		t.Fatalf("%d tensors of %d", seen, len(state))
	}
	// An ordinary directory and a client of the block protocol get the same bytes out of it.
	out := filepath.Join(host, "restored")
	rd, err := b.FileTreeOpenReader(group, 2)
	mustOK(t, err)
	_, err = rd.Export("", out, false)
	mustOK(t, err)
	mustOK(t, rd.Close())
	if x, y := df151Host(t, out, false), df151Host(t, two, false); x != y {
		t.Fatalf("restored:\n%s\nwant:\n%s", x, y)
	}
	sock, _, _ = df160Serve(t, nbdStore{b}, false)
	k = df160Dial(t, sock).open(fmt.Sprintf("%s@%d", vol, diskGen), true)
	for off := 0; off < len(frozen); off += 1 << 20 {
		if rep := k.ok(0, df160Read, uint64(off), 1<<20, nil); !bytes.Equal(rep.data, frozen[off:off+1<<20]) {
			t.Fatalf("the disk's MiB %d differs over NBD", off>>20)
		}
	}
	k.close()
	df145Verify(t, b)
}

// df163Woven lists the files of a generation that have woven extents.
func df163Woven(t *testing.T, s *Store, id string, gen uint64) (out []string) {
	t.Helper()
	r, err := s.FileTreeOpenReader(id, gen)
	mustOK(t, err)
	defer r.Close()
	mustOK(t, r.Walk("", func(i FileTreeInfo) error {
		if i.Type == 0 {
			if _, w := df162Expand(t, r, i.Path); w > 0 {
				out = append(out, i.Path)
			}
		}
		return nil
	}))
	return out
}
