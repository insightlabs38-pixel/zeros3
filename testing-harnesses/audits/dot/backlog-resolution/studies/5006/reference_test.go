package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeHtsgetReference5006(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_HTSGET5005")
	dest := os.Getenv("ZS_HTSGET5006")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("lab"); e != nil {
		t.Fatal(e)
	}
	type query struct {
		Kind, Reference     string
		Start, End, Records int64
		Exact               bool
	}
	for _, fn := range []string{"index.vcf", "longrefs.vcf"} {
		raw, e := os.ReadFile(filepath.Join(root, fn))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("lab", fn, raw, "text/plain", nil); e != nil {
			t.Fatal(e)
		}
		tree := newUUIDv7()
		lay := IntervalsLayout{Preset: "vcf"}
		r, e := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &lay, Source: &ComposeSource{Bucket: "lab", Key: fn}})
		if e != nil {
			t.Fatal(e)
		}
		v, e := s.IntervalsVerify(ctx, tree, r.Generation)
		if e != nil || !v.OK || v.Root != r.Root {
			t.Fatal(v, e)
		}
		var full bytes.Buffer
		_, e = s.IntervalsExport(ctx, tree, r.Generation, r.Commitment, &full, nil)
		if e != nil || !bytes.Equal(full.Bytes(), raw) {
			t.Fatal("full", fn, e)
		}
		if fn == "longrefs.vcf" {
			var out bytes.Buffer
			q, e := s.IntervalsQuery(ctx, IntervalsQuery{Tree: tree, Generation: r.Generation, Commitment: r.Commitment, Regions: []string{"1:10009999919-10010000110"}}, &out)
			if e != nil || q.Records != 192 {
				t.Fatal("native long coordinate range", q, e)
			}
			t.Logf("native_longrefs rows=%d root=%s SHA=%x", q.Records, q.Root, sha256.Sum256(out.Bytes()))
			continue
		}
		if e = os.WriteFile(filepath.Join(dest, "full.vcf"), full.Bytes(), 0600); e != nil {
			t.Fatal(e)
		}
		var hdr bytes.Buffer
		for _, l := range bytes.SplitAfter(raw, []byte{'\n'}) {
			if len(l) > 0 && l[0] == '#' {
				hdr.Write(l)
			}
		}
		if e = os.WriteFile(filepath.Join(dest, "header.vcf"), hdr.Bytes(), 0600); e != nil {
			t.Fatal(e)
		}
		f, e := os.Open(os.Getenv("ZS_HTSGET_ORACLE"))
		if e != nil {
			t.Fatal(e)
		}
		sc := bufio.NewScanner(f)
		i := 0
		for sc.Scan() {
			var x query
			if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
				t.Fatal(e)
			}
			if x.Kind != "region" {
				continue
			}
			if !x.Exact || x.Start < 0 || x.End <= x.Start {
				t.Fatal(x)
			}
			var out bytes.Buffer
			rec, e := s.IntervalsQuery(ctx, IntervalsQuery{Tree: tree, Generation: r.Generation, Commitment: r.Commitment, Regions: []string{fmt.Sprintf("%s:%d-%d", x.Reference, x.Start+1, x.End)}, Header: true}, &out)
			if e != nil || rec.Records != x.Records || rec.Root != r.Root {
				t.Fatal(x, rec, e)
			}
			if !bytes.HasPrefix(out.Bytes(), hdr.Bytes()) {
				t.Fatal("header")
			}
			if e = os.WriteFile(filepath.Join(dest, fmt.Sprintf("query%02d.vcf", i)), out.Bytes(), 0600); e != nil {
				t.Fatal(e)
			}
			t.Logf("query=%d region=%s:%d-%d records=%d pages=%d bytes_read=%d SHA=%x", i, x.Reference, x.Start, x.End, rec.Records, rec.PagesRead, rec.BytesRead, sha256.Sum256(out.Bytes()))
			i++
		}
		if e = sc.Err(); e != nil || i != 48 {
			t.Fatal(i, e)
		}
		f.Close()
		bad := strings.Repeat("0", 64)
		if _, e = s.IntervalsQuery(ctx, IntervalsQuery{Tree: tree, Generation: r.Generation, Commitment: bad, Regions: []string{"1:1-2"}}, nil); e == nil {
			t.Fatal("wrong commitment")
		}
	}
}
