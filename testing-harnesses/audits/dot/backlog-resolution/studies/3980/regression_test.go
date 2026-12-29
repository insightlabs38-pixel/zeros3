package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeHostRollbackRestore3980(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	body, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	target := filepath.Join(t.TempDir(), "host")
	must(os.Mkdir(target, 0750))
	must(os.Mkdir(filepath.Join(target, "d"), 0750))
	for i := 0; i < 32; i++ {
		p := filepath.Join(target, "d", fmt.Sprintf("f%02d", i))
		n := 128 << 10
		must(os.WriteFile(p, body[i*n:i*n+n], 0640))
	}
	must(os.Link(filepath.Join(target, "d/f00"), filepath.Join(target, "alias")))
	must(os.Symlink("d/f00", filepath.Join(target, "symlink")))
	must(os.WriteFile(filepath.Join(target, "extra"), body[500000:565536], 0644))
	f, e := os.OpenFile(filepath.Join(target, "sparse"), os.O_CREATE|os.O_RDWR, 0640)
	must(e)
	must(f.Truncate(16 << 20))
	for _, off := range []int64{1 << 20, 8 << 20} {
		n, e := f.WriteAt(body[off/8:off/8+65536], off)
		must(e)
		if n != 65536 {
			t.Fatal("short")
		}
	}
	must(f.Close())
	must(syscall.Setxattr(filepath.Join(target, "d/f00"), "user.zs.rollback", []byte("old"), 0))
	stamp := time.Unix(1700000000, 123456789)
	for _, p := range []string{"d/f00", "d", "."} {
		must(os.Chtimes(filepath.Join(target, p), stamp, stamp))
	}
	// Independent host semantic digest: sorted relative paths, full bytes, inode alias classes,
	// modes/owners/mtime and our deliberately set user xattr (reserved restore origin not content).
	hostDigest := func(dir string) ([32]byte, int64) {
		h := sha256.New()
		seen := map[[2]uint64]string{}
		var allocated int64
		must(filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			i, e := os.Lstat(p)
			if e != nil {
				return e
			}
			st := i.Sys().(*syscall.Stat_t)
			key := [2]uint64{uint64(st.Dev), st.Ino}
			fmt.Fprintf(h, "%q %d %d %d %d.%d\n", rel, uint32(i.Mode()), st.Uid, st.Gid, i.ModTime().Unix(), i.ModTime().Nanosecond())
			if i.Mode().IsRegular() {
				if prior, ok := seen[key]; ok {
					fmt.Fprintf(h, "link %q\n", prior)
				} else {
					seen[key] = rel
					allocated += st.Blocks * 512
				}
				f, e := os.Open(p)
				if e != nil {
					return e
				}
				v := sha256.New()
				n, e := io.Copy(v, f)
				e = errors.Join(e, f.Close())
				if e != nil {
					return e
				}
				fmt.Fprintf(h, "file %d %x\n", n, v.Sum(nil))
				buf := make([]byte, 256)
				n2, e := syscall.Getxattr(p, "user.zs.rollback", buf)
				if e == nil {
					fmt.Fprintf(h, "xattr %x\n", buf[:n2])
				} else if e != syscall.ENODATA {
					return e
				}
			}
			if i.Mode()&os.ModeSymlink != 0 {
				v, e := os.Readlink(p)
				if e != nil {
					return e
				}
				fmt.Fprintf(h, "symlink %q\n", v)
			}
			return nil
		}))
		return [32]byte(h.Sum(nil)), allocated
	}
	original, hostAllocated := hostDigest(target)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	cap, e := w.SyncDir(target, "/", FileTreeSyncOptions{Checksum: true})
	must(e)
	if len(cap.Changing) != 0 {
		t.Fatal("unstable source")
	}
	old, e := w.Commit()
	must(e)
	must(w.Close())
	oldReader, e := s.FileTreeOpenReader(old.Tree, old.Gen)
	must(e)
	oldDigest, e := oldReader.Digest()
	must(e)
	must(oldReader.Close())
	u1, e := s.Usage(UsageOptions{})
	must(e)
	w, e = s.FileTreeOpen(old.Tree, old.Gen)
	must(e)
	h, e := w.OpenFile("/d/f04", os.O_WRONLY, 0)
	must(e)
	n, e := h.WriteAt(body[7000000:7016384], 4096)
	must(e)
	if n != 16384 {
		t.Fatal("short edit")
	}
	must(h.Close())
	mode := uint32(0600)
	must(w.SetAttr("/d/f00", FileTreeAttr{Mode: &mode}))
	must(w.SetXattr("/d/f00", "user.zs.rollback", []byte("new")))
	must(w.Remove("/extra"))
	must(w.Link("/d/f07", "/newalias"))
	fresh, e := w.Commit()
	must(e)
	must(w.Close())
	u2, e := s.Usage(UsageOptions{})
	must(e)
	restore := func(root *FileTreeRoot, check func(string) error) (TreeRestoreResult, error) {
		src := &treeStore{s: s}
		defer src.close()
		return restoreTree(context.Background(), treeRestoreConfig{Source: src, Tree: root.Tree, Gen: root.Gen, Out: target, Update: true, Delete: true, Owners: false, Check: check})
	}
	marker := errors.New("private prepublication check refused")
	req := FileTreeRollbackRestoreRequest{Tree: fresh.Tree, Generation: fresh.Gen, Out: target, Delete: true}
	heads, e := s.fileTreeHeads()
	must(e)
	reject := func(q FileTreeRollbackRestoreRequest, ctx context.Context) {
		res, e := s.FileTreeRestoreWithRollback(ctx, q)
		if e == nil || res.Before != nil || res.PublicationObserved || res.Completed {
			t.Fatal("invalid preflight", e)
		}
	}
	bad := req
	bad.Tree = "no-such-tree"
	reject(bad, context.Background())
	bad = req
	bad.Out = s.root
	reject(bad, context.Background())
	alias := filepath.Join(t.TempDir(), "alias")
	must(os.Symlink(target, alias))
	bad = req
	bad.Out = alias
	reject(bad, context.Background())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	reject(req, ctx)
	after, e := s.fileTreeHeads()
	must(e)
	if len(heads) != len(after) {
		t.Fatal("preflight created a root")
	}
	req.Check = func(string) error { return marker }
	refused, e := s.FileTreeRestoreWithRollback(context.Background(), req)
	if !errors.Is(e, marker) || refused.Before == nil || refused.PublicationObserved || refused.Completed {
		t.Fatal("durable capture on failed restore", e)
	}
	r, e := s.FileTreeOpenReader(refused.Before.Tree, refused.Before.Gen)
	must(e)
	d, e := r.Digest()
	must(e)
	must(r.Close())
	if d != oldDigest {
		t.Fatal("refused before digest")
	}
	req.Check = nil

	if got, _ := hostDigest(target); got != original {
		t.Fatal("failed restore disturbed target")
	}
	applied, e := s.FileTreeRestoreWithRollback(context.Background(), req)
	must(e)
	if !applied.PublicationObserved || !applied.Completed || applied.Before == nil || applied.Before.Tree == refused.Before.Tree {
		t.Fatal("before receipt")
	}
	r1 := applied.Restore
	r, e = s.FileTreeOpenReader(applied.Before.Tree, applied.Before.Gen)
	must(e)
	d, e = r.Digest()
	must(e)
	must(r.Close())
	if d != oldDigest {
		t.Fatal("accepted before digest")
	}
	if r1.Commitment != fmt.Sprintf("%x", fresh.commit) {
		t.Fatal("new receipt")
	}
	if got, _ := hostDigest(target); got == original {
		t.Fatal("new host unchanged")
	}
	// Independently reimport current host into a detached FileTree and compare native complete digest with exact new root.
	captureDigest := func() [32]byte {
		w, e := s.fileTreeNew()
		must(e)
		z, e := w.SyncDir(target, "/", FileTreeSyncOptions{Checksum: true})
		must(e)
		if len(z.Changing) != 0 {
			t.Fatal("unstable target")
		}
		q, e := w.Commit()
		must(e)
		must(w.Close())
		r, e := s.FileTreeOpenReader(q.Tree, q.Gen)
		must(e)
		d, e := r.Digest()
		must(e)
		must(r.Close())
		return d
	}
	nr, e := s.FileTreeOpenReader(fresh.Tree, fresh.Gen)
	must(e)
	newDigest, e := nr.Digest()
	must(e)
	must(nr.Close())
	if d := captureDigest(); d != newDigest {
		t.Fatal("new host native semantic digest", d, newDigest)
	}
	r2, e := restore(applied.Before, nil)
	must(e)
	if r2.Commitment != fmt.Sprintf("%x", applied.Before.commit) {
		t.Fatal("old receipt")
	}
	if got, _ := hostDigest(target); got != original {
		t.Fatal("rollback host semantic mismatch", got, original)
	}
	if d := captureDigest(); d != oldDigest {
		t.Fatal("roundtrip old semantic digest")
	}
	// Controlled owned-fixture failure after native exchange: temporarily
	// move the containing directory at the existing publication test seam.
	// Following durability/cleanup calls see the old path absent. The
	// returned before root must survive and the completion status must differ
	// from the observed publication receipt. Restore the test path immediately.
	parent := filepath.Dir(target)
	moved := parent + ".moved"
	movedOnce := false
	defer func() {
		testHook = nil
		if movedOnce {
			if _, e := os.Lstat(parent); os.IsNotExist(e) {
				_ = os.Rename(moved, parent)
			}
		}
	}()
	testHook = func(point string) {
		if point == hookRestorePublished && !movedOnce {
			if e := os.Rename(parent, moved); e != nil {
				t.Fatal(e)
			}
			movedOnce = true
		}
	}
	post, postErr := s.FileTreeRestoreWithRollback(context.Background(), req)
	testHook = nil
	if movedOnce {
		must(os.Rename(moved, parent))
	}
	if !movedOnce || postErr == nil || post.Before == nil || !post.PublicationObserved || post.Completed {
		t.Fatal("post-publication receipt", postErr)
	}
	rb, e := s.FileTreeOpenReader(post.Before.Tree, post.Before.Gen)
	must(e)
	back, e := rb.Digest()
	must(e)
	must(rb.Close())
	if back != oldDigest {
		t.Fatal("post-failure capture")
	}
	_, e = restore(post.Before, nil)
	must(e)
	if got, _ := hostDigest(target); got != original {
		t.Fatal("post-failure rollback exact")
	}

	r, e = s.FileTreeOpenReader(old.Tree, old.Gen)
	must(e)
	same, e := r.Digest()
	must(e)
	must(r.Close())
	if same != oldDigest {
		t.Fatal("capture mutated")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual host capture files=%d bytesRead=%d hostAllocated=%d nativeBefore=%d nativeWithNext=%d forwardUnchanged=%d rollbackUnchanged=%d forwardWritten=%d rollbackWritten=%d receipts exact", cap.Created, cap.BytesRead, hostAllocated, u1.Allocated, u2.Allocated, r1.UnchangedBytes, r2.UnchangedBytes, r1.Written, r2.Written)
}
