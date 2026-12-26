package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

var creds1776 = Credentials{AccessKeyID: "OWNED1776", SecretAccessKey: "LocalSeparateBulkOnly"}

type peer1776 struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	cfg syncClientConfig
	err bytes.Buffer
}

func startPeer1776(t *testing.T, root string) *peer1776 {
	t.Helper()
	x := &peer1776{cmd: exec.Command(os.Args[0], "-test.run=^TestBacklogNativeBulkSeparateProcesses1776$")}
	x.cmd.Env = append(os.Environ(), "ZS_BULK_PEER_ROOT_1776="+root)
	var e error
	x.in, e = x.cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	out, e := x.cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	x.cmd.Stderr = &x.err
	if e = x.cmd.Start(); e != nil {
		t.Fatal(e)
	}
	scan := bufio.NewScanner(out)
	if !scan.Scan() || !strings.HasPrefix(scan.Text(), "http://127.0.0.1:") {
		x.in.Close()
		x.cmd.Wait()
		t.Fatal("peer ready", scan.Text(), x.err.String())
	}
	x.cfg = syncClientConfig{Endpoint: scan.Text(), Creds: creds1776, Region: "us-east-1"}
	return x
}
func (x *peer1776) close(t *testing.T) {
	t.Helper()
	if x.cmd == nil {
		return
	}
	x.in.Close()
	if e := x.cmd.Wait(); e != nil {
		t.Fatal(e, x.err.String())
	}
	x.cmd = nil
}
func TestBacklogNativeBulkSeparateProcesses1776(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if root := os.Getenv("ZS_BULK_PEER_ROOT_1776"); root != "" {
		s, e := OpenStore(root)
		ok(e)
		server := httptest.NewServer(NewServer(s, creds1776, "us-east-1"))
		fmt.Println(server.URL)
		_, _ = io.Copy(io.Discard, os.Stdin)
		server.Close()
		ok(s.Close())
		os.Exit(0)
	}
	srcRoot := t.TempDir()
	s, e := OpenStore(srcRoot)
	ok(e)
	ok(s.CreateBucket("fixture"))
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	seen := map[string]bool{}
	var descs []syncChunkDescriptor
	for i := range 192 {
		off := i * 32768
		length := 4096 + (i%8)*4096
		k := fmt.Sprintf("key-%03d", i)
		_, e = s.PutObject("fixture", k, src[off:off+length], "", nil)
		ok(e)
		_, m, e := s.HeadObject("fixture", k)
		ok(e)
		for _, c := range m.Chunks {
			if !seen[c.SHA256] {
				seen[c.SHA256] = true
				descs = append(descs, syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length})
			}
		}
	}
	batch := planBulkBatches(descs, bulkPolicyFor())[0]
	want := map[string][]byte{}
	for _, d := range batch {
		sum, e := decodeHexSHA256(d.SHA256)
		ok(e)
		p, e := s.casRead(sum)
		ok(e)
		want[d.SHA256] = p
	}
	ok(s.Close())
	p := startPeer1776(t, srcRoot)
	defer p.close(t)
	var reference bytes.Buffer
	ok(fetchBulkChunksStock1771(t.Context(), p.cfg, batch, nil, &reference))
	frame := bytes.Clone(reference.Bytes())
	roots := []string{t.TempDir(), t.TempDir()}
	ds := []*peer1776{startPeer1776(t, roots[0]), startPeer1776(t, roots[1])}
	defer ds[0].close(t)
	defer ds[1].close(t)
	fetch := func(cfg syncClientConfig, owned bool, keep *bytes.Buffer) {
		var e error
		if owned {
			e = fetchBulkChunks(t.Context(), cfg, batch, nil, keep)
		} else {
			e = fetchBulkChunksStock1771(t.Context(), cfg, batch, nil, keep)
		}
		ok(e)
		if !bytes.Equal(keep.Bytes(), frame) {
			t.Fatal("frame")
		}
	}
	for trial := range 8 {
		for _, owned := range []bool{trial%2 == 0, trial%2 != 0} {
			keep := bytes.NewBuffer(make([]byte, 0, bulkFrameCap()))
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			fetch(p.cfg, owned, keep)
			fetchTime := time.Since(start)
			runtime.ReadMemStats(&b)
			idx := 0
			if owned {
				idx = 1
			}
			uploadStart := time.Now()
			ok(uploadBulkFrame(t.Context(), ds[idx].cfg, keep.Bytes()))
			up := time.Since(uploadStart)
			t.Logf("separate1776 warm trial=%d owned=%t fetch_ns=%d upload_ns=%d alloc=%d bytes=%d", trial, owned, fetchTime.Nanoseconds(), up.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, len(frame))
		}
	}
	p.close(t)
	for trial := range 3 {
		for _, owned := range []bool{trial%2 == 0, trial%2 != 0} {
			cold := startPeer1776(t, srcRoot)
			keep := bytes.NewBuffer(make([]byte, 0, bulkFrameCap()))
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			fetch(cold.cfg, owned, keep)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			cold.close(t)
			t.Logf("separate1776 cold trial=%d owned=%t fetch_ns=%d alloc=%d bytes=%d", trial, owned, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, len(frame))
		}
	}
	for i, x := range ds {
		x.close(t)
		d, e := OpenStore(roots[i])
		ok(e)
		for _, row := range batch {
			sum, e := decodeHexSHA256(row.SHA256)
			ok(e)
			p, e := d.casRead(sum)
			ok(e)
			if !bytes.Equal(p, want[row.SHA256]) {
				t.Fatal(row)
			}
		}
		v, e := d.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		ok(d.Close())
	}
}
func fetchBulkChunksStock1771(ctx context.Context, cfg syncClientConfig, descs []syncChunkDescriptor, emit func(i int, data []byte) error, keep *bytes.Buffer) error {
	req, err := encodeBulkDescriptors(bulkKindFetch, descs)
	if err != nil {
		return err
	}
	resp, err := cfg.signAndDoStream(ctx, http.MethodPost, zeros3BulkFetchPath, req, map[string]string{"Content-Type": "application/octet-stream"})
	if err != nil {
		return fmt.Errorf("bulk fetch request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return bulkStatusError("bulk fetch", resp)
	}
	var body io.Reader = resp.Body
	if keep != nil {
		body = io.TeeReader(io.LimitReader(body, bulkFrameSize(bulkKindData, descs)+1), keep)
	}
	return readBulkDataStock1771(body, descs, emit)
}

// readBulkData checks that a bulk fetch's frame holds exactly descs and passes each chunk to emit.
func readBulkDataStock1771(body io.Reader, descs []syncChunkDescriptor, emit func(i int, data []byte) error) error {
	br, err := newBulkReader(io.LimitReader(body, bulkFrameSize(bulkKindData, descs)+1), bulkKindData, bulkBatchLimits)
	if err != nil {
		return fmt.Errorf("bulk fetch response: %w", err)
	}
	if int(br.left) != len(descs) || br.total != uint64(bulkDescriptorBytes(descs)) {
		return bulkFramingError("bulk fetch response does not describe the requested %d chunks", len(descs))
	}
	scratch := make([]byte, maxSyncChunkBytes)
	for i, d := range descs {
		rec, err := br.next(scratch)
		if err != nil {
			if err == io.EOF {
				err = bulkFramingError("response ended after %d of %d chunks", i, len(descs))
			}
			return fmt.Errorf("bulk fetch response: %w", err)
		}
		if hex.EncodeToString(rec.sum[:]) != strings.ToLower(d.SHA256) || int64(rec.length) != d.Length {
			return bulkFramingError("bulk fetch response record %d is not the requested chunk %s", i, d.SHA256)
		}
		if emit != nil {
			if err := emit(i, rec.payload); err != nil {
				return err
			}
		}
	}
	if err := br.finish(); err != nil {
		return fmt.Errorf("bulk fetch response: %w", err)
	}
	return nil
}
