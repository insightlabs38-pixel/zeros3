package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeNixNarInfo3553(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type obj struct {
		Store     string
		Fields    map[string]string
		WireSHA   string `json:"wire_sha"`
		NarSHA    string `json:"nar_sha"`
		Raw       string `json:"raw_narinfo"`
		Wire, Nar int64
	}
	var r struct {
		Source, Dependent string
		Rows              []struct {
			Codec   string
			Objects []obj
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3550/out/result.json")
	must(e)
	must(json.Unmarshal(b, &r))
	d := "/workspace/scratch/59970b1bf780/zs-nar3543"
	ctx := context.Background()
	nixHashes := map[string][32]byte{}
	count := 0
	for _, q := range r.Rows {
		for _, x := range q.Objects {
			n, e := ParseNixNarInfo([]byte(x.Raw))
			must(e)
			if n.StorePath != x.Store || n.URL != x.Fields["URL"] || n.Compression != q.Codec || n.CA != x.Fields["CA"] || fmt.Sprintf("%x", n.FileHash) != x.WireSHA || fmt.Sprintf("%x", n.NarHash) != x.NarSHA || len(n.Signatures) != 0 {
				t.Fatal("actual metadata mismatch", n)
			}
			p := filepath.Join(d, "binary-"+q.Codec+"-a", n.URL)
			f, e := os.Open(p)
			must(e)
			st, e := f.Stat()
			must(e)
			must(n.VerifyWire(ctx, f, st.Size()))
			must(f.Close())
			name := "original.nar"
			if x.Store == r.Dependent {
				name = "dependent-cache.nar"
				if len(n.References) != 1 || n.References[0] != filepath.Base(r.Source) || n.CAKind != "text" {
					t.Fatal("actual text reference", n)
				}
				f, e := os.Open(r.Dependent)
				must(e)
				st, e := f.Stat()
				must(e)
				must(n.VerifyFlatCA(ctx, f, st.Size()))
				must(f.Close())
			} else if len(n.References) != 0 || n.CAKind != "fixed:r" || n.CAHash != n.NarHash {
				t.Fatal("actual recursive source content address")
			}
			f, e = os.Open(filepath.Join(d, name))
			must(e)
			st, e = f.Stat()
			must(e)
			must(n.VerifyNAR(ctx, f, st.Size()))
			must(f.Close())
			if old, ok := nixHashes[x.Store]; ok && old != n.NarHash {
				t.Fatal("compression changed NAR identity")
			}
			nixHashes[x.Store] = n.NarHash
			if q.Codec == "bzip2" {
				without := strings.Replace(x.Raw, "Compression: bzip2\n", "", 1)
				a, e := ParseNixNarInfo([]byte(without))
				must(e)
				if a.Compression != "bzip2" || a.NarHash != n.NarHash {
					t.Fatal("documented default")
				}
			}
			if q.Codec == "zstd" {
				for _, bad := range []string{x.Raw + "FileSize: 1\n", strings.Replace(x.Raw, "FileHash: sha256:", "FileHash: sha512:", 1), strings.Replace(x.Raw, "NarSize: ", "NarSize: -", 1), strings.Replace(x.Raw, "References: ", "References: invalid ", 1), strings.Replace(x.Raw, "StorePath: /", "StorePath: relative/", 1)} {
					if _, e := ParseNixNarInfo([]byte(bad)); e == nil {
						t.Fatal("invalid metadata accepted")
					}
				}
				a, e := ParseNixNarInfo([]byte(x.Raw + "Sig: local-unverified:opaque\nFuture-Field: preserved\n"))
				must(e)
				if len(a.Signatures) != 1 || len(a.Extra) != 1 || a.Extra[0].Value != "preserved" {
					t.Fatal("metadata preservation")
				}
				if e := n.VerifyWire(ctx, bytes.NewReader(nil), n.FileSize+1); e == nil {
					t.Fatal("wrong wire size")
				}
				raw, e := os.ReadFile(p)
				must(e)
				raw[len(raw)-1] ^= 1
				if e := n.VerifyWire(ctx, bytes.NewReader(raw), int64(len(raw))); e == nil {
					t.Fatal("wrong wire digest")
				}
				canceled, cancel := context.WithCancel(ctx)
				cancel()
				if e := n.VerifyNAR(canceled, bytes.NewReader(nil), n.NarSize); e != context.Canceled {
					t.Fatal("verification cancellation", e)
				}
			}
			count++
			t.Logf("actual codec=%s object=%s transport=%d NAR=%d refs=%d CA=%s", q.Codec, filepath.Base(x.Store), n.FileSize, n.NarSize, len(n.References), n.CAKind)
		}
	}
	if count != 10 || len(nixHashes) != 2 {
		t.Fatal(count, len(nixHashes))
	}
	if _, e := nixNarSHA("sha256:" + strings.Repeat("z", 52)); e == nil {
		t.Fatal("noncanonical high digest bits")
	}
}
