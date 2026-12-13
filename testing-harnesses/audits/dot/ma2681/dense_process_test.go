package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"
)

func ma2681DensePeer(t *testing.T) syncClientConfig {
	t.Helper()
	binary := os.Getenv("MA2681_DENSE")
	if binary == "" {
		t.Fatal("dense executable is not configured")
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	mustOK(t, e)
	addr := l.Addr().String()
	mustOK(t, l.Close())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	cred := Credentials{AccessKeyID: "dense-peer-test", SecretAccessKey: "ma2681-local-interop-test-secret"}
	c := exec.CommandContext(ctx, binary, "serve", "-store", t.TempDir(), "-addr", addr,
		"-access-key", cred.AccessKeyID, "-secret-key", cred.SecretAccessKey, "-namespace-projection")
	if e = c.Start(); e != nil {
		cancel()
		t.Fatal(e)
	}
	t.Cleanup(func() { cancel(); _ = c.Wait() })
	for {
		conn, e := net.DialTimeout("tcp", addr, 40*time.Millisecond)
		if e == nil {
			mustOK(t, conn.Close())
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("dense owner process never listened")
		case <-time.After(10 * time.Millisecond):
		}
	}
	dest := syncClientConfig{Endpoint: "http://" + addr, Bucket: "b", Creds: cred, Region: defaultRegion}
	resp, _, e := dest.signAndDo(ctx, http.MethodPut, "/b", nil, nil)
	mustOK(t, e)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dense owner bucket response %d", resp.StatusCode)
	}
	return dest
}

func TestMA2681SparseAndActualDenseProcessesReplicateExact(t *testing.T) {
	dest := ma2681DensePeer(t)
	src := newAuthLab(t)
	const n = 20
	content := map[string][]byte{}
	for i := range n {
		k := fmt.Sprintf("actual%03d", i)
		v := genRandomBytes(int64(26810+i), 4096+17*i)
		content[k] = v
		src.put(k, v)
	}
	_, current := fb16TestServer(t, src, "sparse-test", true, false)
	cfg := namespaceReplicateConfig{Source: current, Dest: dest, Incremental: true, NativeBatch: true}
	check := func(label string, writes int) {
		got, e := replicateNamespace(cfg)
		mustOK(t, e)
		if !got.Reconciled || !got.OK() || got.Replicated != writes || got.Discovered != writes {
			t.Fatalf("%s: %+v", label, got)
		}
		for name, want := range content {
			resp, bytesOut, e := dest.signAndDo(context.Background(), http.MethodGet, "/b/"+name, nil, nil)
			mustOK(t, e)
			if resp.StatusCode != 200 || !bytes.Equal(bytesOut, want) {
				t.Fatalf("%s: dense owner returned another body for %s", label, name)
			}
		}
		t.Logf("MA2681 phase=%s published=%d exact_keys=%d", label, writes, len(content))
	}
	check("initial", n)
	check("unchanged", 0)
	content["actual011"] = genRandomBytes(27810, 18371)
	src.put("actual011", content["actual011"])
	content["actual020"] = []byte("another body after fingerprint traversal")
	src.put("actual020", content["actual020"])
	check("after_edits", 2)
}
