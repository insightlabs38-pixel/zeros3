package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func tree1616OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

func TestBacklogTreeRetry1616(t *testing.T) {
	src, e := os.ReadFile("/tmp/zs-base199/zeros3.go")
	tree1616OK(t, e)
	data := src[:64<<10]
	sum := sha256.Sum256(data)
	id := hex.EncodeToString(sum[:])
	local, e := OpenStore(t.TempDir())
	tree1616OK(t, e)
	defer local.Close()
	_, e = local.casWriteSum(sum, data)
	tree1616OK(t, e)
	w, e := local.fileTreeNew()
	tree1616OK(t, e)
	f, e := w.OpenFile("target", os.O_CREATE|os.O_RDWR, 0644)
	tree1616OK(t, e)
	_, e = f.MapChunks([]FileTreePiece{{SHA256: id, Length: int64(len(data))}}, int64(len(data)))
	tree1616OK(t, e)
	tree1616OK(t, f.Close())
	root, e := w.Commit()
	tree1616OK(t, e)
	tree1616OK(t, w.Close())
	rd, e := local.FileTreeOpenReader(root.Tree, root.Gen)
	tree1616OK(t, e)
	defer rd.Close()
	info, e := rd.Stat("target")
	tree1616OK(t, e)
	old, e := rd.st.view.extents(info.Ino, 0, ftMaxFile)
	tree1616OK(t, e)
	if len(old) != 1 || old[0].sum != sum || old[0].start() != int64(len(data)) {
		t.Fatal("native prior extent fixture", old)
	}
	remote, e := OpenStore(t.TempDir())
	tree1616OK(t, e)
	defer remote.Close()
	rr, e := remote.FileTreeCreate()
	tree1616OK(t, e)
	cred := Credentials{AccessKeyID: "LOCAL1616", SecretAccessKey: "OwnedTreeMissingRetryOnly"}
	server := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer server.Close()
	cfg := syncClientConfig{Endpoint: server.URL, Bucket: "b", Key: "k", Creds: cred, Region: "us-east-1"}
	d, e := newTreeSend(cfg, 1, 0)
	tree1616OK(t, e)
	host := filepath.Join(t.TempDir(), "content")
	tree1616OK(t, os.WriteFile(host, data, 0644))
	fi, e := os.Lstat(host)
	tree1616OK(t, e)
	work := &treeWork{host: host, fi: fi, old: old, size: int64(len(data)), pieces: []FileTreePiece{{SHA256: id, Length: int64(len(data))}}, op: ftAttrOp("target", ftHostAttr(fi))}
	work.op.Op = "put"
	d.ops = []*treeWork{work}
	if len(d.places) != 0 || !d.inTree(sum) || work.has(&work.pieces[0], 0) {
		t.Fatal("old geometry must skip upload but require new position")
	}
	// Actual signed apply initially lacks the chunk; exact resend must
	// resolve the offered placement without materializing all old chunks.
	q := volValues("tree", rr.Tree, "expect", fmt.Sprint(rr.Gen), "commitment", hex.EncodeToString(rr.commit[:]))
	res, wire, e := d.apply(q)
	tree1616OK(t, e)
	if res.Status != "committed" || d.chunks.Load() != 1 || d.sent.Load() != int64(len(data)) || wire <= 0 {
		t.Fatal("actual recovery", res.Status, d.chunks.Load(), d.sent.Load(), wire)
	}
	check, e := remote.FileTreeOpenReader(rr.Tree, 0)
	tree1616OK(t, e)
	defer check.Close()
	body, e := check.Open("target")
	tree1616OK(t, e)
	got := make([]byte, len(data))
	n, e := body.ReadAt(got, 0)
	if e != nil || n != len(got) || !bytes.Equal(got, data) {
		t.Fatal("exact committed result", n, e)
	}
	rep, e := remote.Verify(true)
	tree1616OK(t, e)
	if !rep.OK() {
		t.Fatal(rep.Issues)
	}
	// Peer cannot ask for bytes not in the actual prepared operation.
	wrong := hex.EncodeToString(make([]byte, 32))
	if _, e = d.againPlaces([]syncChunkDescriptor{{wrong, int64(len(data))}}); e == nil {
		t.Fatal("unoffered accepted")
	}
	if _, e = d.againPlaces([]syncChunkDescriptor{{id, int64(len(data)) - 1}}); e == nil {
		t.Fatal("wrong length accepted")
	}
	// Known locations are the common path; avoid scanning operations.
	d.places[sum] = treePlace{host, 0, len(data)}
	saved := d.ops
	d.ops = nil
	if at, e := d.againPlaces([]syncChunkDescriptor{{id, int64(len(data))}}); e != nil || len(at) != 1 || at[0].path != host {
		t.Fatal("direct retry location", at, e)
	}
	d.ops = saved
	// Host changed after preparation; exact digest refuses replacement.
	tree1616OK(t, os.WriteFile(host, bytes.Repeat([]byte{7}, len(data)), 0644))
	if e = d.again([]syncChunkDescriptor{{id, int64(len(data))}}); !errors.Is(e, errTreeHostChanged) {
		t.Fatal("changed content allowed", e)
	}
	tree1616OK(t, os.Remove(host))
	tree1616OK(t, syscall.Mkfifo(host, 0600))
	if e = d.again([]syncChunkDescriptor{{id, int64(len(data))}}); !errors.Is(e, errTreeHostChanged) {
		t.Fatal("FIFO retry allowed", e)
	}
	t.Logf("tree1616 exact native missing-chunk recovery, chunk=%d body=%d batch wire=%d, unoffered/wrong-length and changed host/FIFO rejected", d.chunks.Load(), len(data), wire)
}
