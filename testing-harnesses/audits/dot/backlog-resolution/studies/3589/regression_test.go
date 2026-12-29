package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type shortNARListing3589 struct{}

func (shortNARListing3589) Write(p []byte) (int, error) { return len(p) / 2, nil }
func TestBacklogNativeNARListing3589(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	var input struct{ Objects []struct{ Store, Raw string } }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3580/out/producers.json")
	must(e)
	must(json.Unmarshal(b, &input))
	src := map[string]string{}
	for _, x := range input.Objects {
		src[x.Store] = x.Raw
	}
	var rows []struct {
		Codec, Store, File string
		ListingSHA         string `json:"listing_sha"`
		Nodes              int
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3587/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	base := "/workspace/scratch/59970b1bf780/zs-nar3543"
	check := func(narpath, expected string, nodes int, sha string) {
		f, e := os.Open(narpath)
		must(e)
		st, e := f.Stat()
		must(e)
		v, e := OpenNAR(f, st.Size(), 0, 0)
		must(e)
		defer f.Close()
		defer v.Close()
		var out bytes.Buffer
		n, e := v.WriteNARListing(ctx, &out)
		must(e)
		want, e := os.ReadFile(expected)
		must(e)
		if !bytes.Equal(out.Bytes(), want) || n != int64(len(want)) || fmt.Sprintf("%x", sha256.Sum256(out.Bytes())) != sha || (nodes != 0 && v.NodeCount() != nodes) {
			t.Fatal("official exact listing", narpath, n, v.NodeCount())
		}
		if _, e = v.WriteNARListing(ctx, shortNARListing3589{}); e != io.ErrShortWrite {
			t.Fatal("short listing sink", e)
		}
	}
	count := 0
	for _, x := range rows {
		if x.Codec != "none" {
			continue
		}
		check(src[x.Store], filepath.Join(base, "listing3587-none", x.File), x.Nodes, x.ListingSHA)
		count++
	}
	var special []struct {
		Name, Nar, Listing string
		ListingSHA         string `json:"listing_sha"`
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3588/out/result.json")
	must(e)
	must(json.Unmarshal(b, &special))
	for _, x := range special {
		if x.Name == "valid" {
			check(x.Nar, x.Listing, 0, x.ListingSHA)
			raw, e := os.ReadFile(x.Nar)
			must(e)
			prefixed := append(bytes.Repeat([]byte{0xaa}, 13), raw...)
			v, e := OpenNAR(bytes.NewReader(prefixed), int64(len(prefixed)), 13, int64(len(raw)))
			must(e)
			var out bytes.Buffer
			_, e = v.WriteNARListing(ctx, &out)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(out.Bytes())) != x.ListingSHA {
				t.Fatal("selected NAR-relative offsets")
			}
			c, cancel := context.WithCancel(ctx)
			cancel()
			out.Reset()
			if _, e = v.WriteNARListing(c, &out); e != context.Canceled || out.Len() != 0 {
				t.Fatal("listing canceled", e)
			}
			must(v.Close())
		} else {
			f, e := os.Open(x.Nar)
			must(e)
			st, e := f.Stat()
			must(e)
			v, e := OpenNAR(f, st.Size(), 0, 0)
			must(e)
			var out bytes.Buffer
			if _, e = v.WriteNARListing(ctx, &out); e == nil || out.Len() != 0 {
				t.Fatal("raw name listing should refuse lossless conversion", e, out.Len())
			}
			must(v.Close())
			must(f.Close())
		}
	}
	t.Logf("actual %d official transport-independent listings + Unicode escaping fixture and raw-name refusal exact", count)
}
