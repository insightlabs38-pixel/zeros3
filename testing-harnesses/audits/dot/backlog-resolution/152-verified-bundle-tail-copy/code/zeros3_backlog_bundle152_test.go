package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func verifyRemoteObject152Legacy(ctx context.Context, rs *remoteStore, key string, o *imageObject) error {
	var w *remoteBundleTail
	var h hash.Hash
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer {
		h = sha256.New()
		if o.entry.Kind != 2 {
			return h
		}
		w = &remoteBundleTail{h: h, b: make([]byte, min(max(o.entry.Size, 0), 1<<20))}
		return w
	})
	if err != nil {
		return fmt.Errorf("remote object %s: %w", key, err)
	}
	if !bytes.Equal(h.Sum(nil), o.entry.SHA256[:]) {
		return fmt.Errorf("remote object %s has a different SHA-256 than its sidecars record", key)
	}
	if o.entry.Kind != 2 {
		return nil
	}
	footer := w.end(16)
	if len(footer) != 16 || string(footer[8:]) != remoteBundleMagic {
		return fmt.Errorf("remote bundle %s has no trailer", key)
	}
	n := binary.LittleEndian.Uint64(footer[:8])
	if n > uint64(w.n-16) {
		return fmt.Errorf("remote bundle %s: trailer exceeds the bytes read", key)
	}
	trbytes := w.end(int(n) + 16)
	var tr remoteBundleTrailer
	if e := json.Unmarshal(trbytes[:int(n)], &tr); e != nil {
		return fmt.Errorf("remote bundle %s: trailer: %w", key, e)
	}
	for _, m := range o.members {
		if !slices.Contains(tr.Members, m) {
			return fmt.Errorf("remote bundle %s does not hold pack %s at %d+%d", key, m.ID, m.Offset, m.Size)
		}
	}
	return nil
}

func TestBacklogBundle152(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	var rows [][]byte
	seen := map[[32]byte]bool{}
	for _, file := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"} {
		p, e := os.ReadFile(filepath.Join(root, file))
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off+(64<<10) <= len(p); off += 64 << 10 {
			q := p[off : off+(64<<10)]
			h := sha256.Sum256(q)
			if !seen[h] {
				seen[h] = true
				rows = append(rows, q)
			}
		}
	}
	if len(rows) < 512 {
		t.Fatalf("real unique records %d", len(rows))
	}
	backend, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer backend.Close()
	if e = backend.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "LOCALBUNDLE152TEST", SecretAccessKey: "OwnedLoopbackOnlyNoExternalCredential152"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	srv := httptest.NewServer(NewServer(backend, creds, "us-east-1"))
	defer srv.Close()
	for _, n := range []int{4, 64, 256} {
		t.Run(fmt.Sprintf("records-%d", 2*n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			s.Close()
			if e = RemoteInit(dir, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: fmt.Sprintf("bundle152/%d", n), Region: "us-east-1"}); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			rs, e := remoteStoreFor(dir)
			if e != nil {
				t.Fatal(e)
			}
			var group []offloadMember
			for j := 0; j < 2; j++ {
				b, e := s.newPackBuilder(tierCold, nil, n)
				if e != nil {
					t.Fatal(e)
				}
				for _, q := range rows[j*n : (j+1)*n] {
					b.Add(sha256.Sum256(q), q)
				}
				p, entries, e := b.Finish()
				if e != nil {
					t.Fatal(e)
				}
				info, e := s.publishPack(tierCold, p, entries)
				if e != nil {
					t.Fatal(e)
				}
				group = append(group, offloadMember{info: info})
			}
			size, verified, _, e := s.offloadObject(t.Context(), rs, group, false)
			if e != nil || size != verified {
				t.Fatal("native full verified offload", e)
			}
			objs, e := imageRemoteInventory(dir)
			if e != nil || len(objs) != 1 {
				t.Fatal("native inventory", e, len(objs))
			}
			for key, obj := range objs {
				if obj.entry.Kind != 2 || len(obj.members) != 2 || obj.entry.Size != size {
					t.Fatal("native bundle shape")
				}
				var body bytes.Buffer
				if e = rs.stream(t.Context(), key, size, func() io.Writer { body.Reset(); return &body }); e != nil {
					t.Fatal(e)
				}
				if sha256.Sum256(body.Bytes()) != obj.entry.SHA256 {
					t.Fatal("native bundle digest")
				}
				want := body.Bytes()[max(0, body.Len()-(1<<20)):]
				for _, chunk := range []int{8192, 32768, 262144} {
					for rep := 0; rep < 4; rep++ {
						for k := 0; k < 2; k++ {
							legacy := (k+rep)%2 == 0
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							for j := 0; j < 8; j++ {
								var w *remoteBundleTail
								h := sha256.New()
								if legacy {
									w = &remoteBundleTail{h: h, b: make([]byte, len(want))}
								} else {
									w = newRemoteBundleTail(h, size)
								}
								for off := 0; off < body.Len(); off += chunk {
									v := body.Bytes()[off:min(body.Len(), off+chunk)]
									if got, e := w.Write(v); e != nil || got != len(v) {
										t.Fatal("write contract", e)
									}
								}
								if !bytes.Equal(h.Sum(nil), obj.entry.SHA256[:]) || !bytes.Equal(w.end(len(want)), want) {
									t.Fatal("full hash/tail differs")
								}
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&b)
							t.Logf("leaf bytes=%d chunk=%d rep=%d legacy=%t ns/op=%d B/op=%d", size, chunk, rep, legacy, elapsed.Nanoseconds()/8, (b.TotalAlloc-a.TotalAlloc)/8)
						}
					}
				}
				for rep := 0; rep < 4; rep++ {
					for k := 0; k < 2; k++ {
						legacy := (k+rep)%2 == 0
						before := rs.snapshot()
						at, cpu := time.Now(), heat93CPU()
						if legacy {
							e = verifyRemoteObject152Legacy(t.Context(), rs, key, obj)
						} else {
							e = verifyRemoteObject(t.Context(), rs, key, obj)
						}
						got := remoteStatsDelta(rs.snapshot(), before)
						if e != nil || got.Gets != 1 || got.GetBytes != size {
							t.Fatal("native independent stream", e, got)
						}
						t.Logf("native bytes=%d rep=%d legacy=%t wall=%s CPU=%s GETs=%d GETbytes=%d", size, rep, legacy, time.Since(at), heat93CPU()-cpu, got.Gets, got.GetBytes)
					}
				}
			}
		})
	}
}
