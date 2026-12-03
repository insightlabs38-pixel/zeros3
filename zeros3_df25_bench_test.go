//go:build df25bench && b6bench && b5locality && b1rangeexperiment

package main

// DF25 structural panel (not a regression test): go test -tags df25bench,b6bench,b5locality,b1rangeexperiment.
// Environment as B6-B10 (ZEROS3_B6_FX, ZEROS3_B6_CORPUS = the make_inputs.py output, ZEROS3_B6_OUT,
// ZEROS3_B6_FAMILIES, ZEROS3_B6_LANES). See testing-harnesses/deep-frontier/DF25.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// df25Families: dev families tune the admission rule; holdout families are run once after it is frozen.
func df25Families(c string) []b6Family {
	hist := func(name, key, pat string, vs ...string) b6Family {
		f := b6Family{name: name}
		for _, v := range vs {
			f.puts = append(f.puts, b6Put{key, filepath.Join(c, fmt.Sprintf(pat, v))})
		}
		return f
	}
	ts := []string{"5.6.3", "5.7.3", "5.8.3", "5.9.3"}
	grep := []string{"3.8", "3.9", "3.10", "3.11"}
	mime := []string{"1.49.0", "1.50.0", "1.51.0", "1.52.0"}
	can := []string{"30001720", "30001750", "30001780", "30001800"}
	sed := []string{"4.6", "4.7", "4.8", "4.9"}
	v4 := []string{"0", "1", "2", "3"}
	return []b6Family{
		// dev
		hist("ts-js", "typescript.js", "df20/typescript-%s.js", ts...),
		hist("ts-tgz", "typescript.tgz", "df20/wire-typescript-%s.js", ts...),
		hist("grep-tar", "grep.tar", "df20/grep-%s.tar", grep...),
		hist("grep-txz", "grep.tar.xz", "df20/wire-grep-%s.tar", grep...),
		hist("mime-json", "mime.json", "df20/mime-db-%s.json", mime...),
		hist("mime-tgz", "mime.tgz", "df20/wire-mime-db-%s.json", mime...),
		hist("mime-sqlite", "mime.db", "sqlite/mime/v%s.db", v4...),
		hist("yq-elf", "yq", "yq/yq-%s", "4.44.1", "4.44.2", "4.44.3", "4.44.5"),
		hist("ctl-rnd", "r.bin", "rnd/r%s.bin", "0", "1", "2"),
		// holdout
		hist("can-json", "caniuse.json", "df20/caniuse-1.0.%s.json", can...),
		hist("can-tgz", "caniuse.tgz", "df20/wire-caniuse-1.0.%s.json", can...),
		hist("can-sqlite", "caniuse.db", "sqlite/caniuse/v%s.db", v4...),
		hist("sed-tar", "sed.tar", "df20/sed-%s.tar", sed...),
		hist("sed-txz", "sed.tar.xz", "df20/wire-sed-%s.tar", sed...),
		hist("bb-elf", "busybox", "bb/%s", "1.31.0-defconfig-multiarch-musl", "1.35.0-x86_64-linux-musl"),
	}
}

// df25Lanes: the optimizer as users get it (default policy, mixed and archive profiles) against the same
// policy with every structural candidate kind eligible (representations, canonical streams, deep streams,
// normalized executables).
func df25Lanes() []b6Lane {
	run := func(p OptimizePolicy, structural, exact bool) func(context.Context, *Store) (any, error) {
		return func(ctx context.Context, s *Store) (any, error) {
			p.Apply, p.noResidual = true, exact
			if structural {
				p.AllowDelta, p.AllowRep, p.Canonical, p.Splice, p.Executables = true, true, true, true, true
			}
			return s.AuthorityOptimize(ctx, p)
		}
	}
	lanes := []b6Lane{{"cdc", nil, ""}}
	for _, prof := range []string{"mixed", "archive"} {
		lanes = append(lanes,
			b6Lane{"ex-" + prof, run(OptimizePolicy{Profile: prof}, false, true), ""}, // exact copies only (DF25 ablation)
			b6Lane{"def-" + prof, run(OptimizePolicy{Profile: prof}, false, false), ""},
			b6Lane{"st-" + prof, run(OptimizePolicy{Profile: prof}, true, false), ""})
	}
	return lanes
}

func df25Campaign(t *testing.T, test func(*testing.T)) {
	b6FamilySet, b6LaneSet = df25Families, df25Lanes
	defer func() { b6FamilySet, b6LaneSet = b6Families, b6Lanes }()
	test(t)
}

func TestDF25Build(t *testing.T) { df25Campaign(t, TestB6Build) }
func TestDF25Lanes(t *testing.T) { df25Campaign(t, TestB6Lanes) }
func TestDF25Reads(t *testing.T) { df25Campaign(t, TestB6Reads) }

// TestDF25Signed reads each family's current object through the signed S3 path of every selected lane at
// the same offsets, cold (page cache dropped, in-process caches emptied), lanes in rotating order: 4 KiB,
// 64 KiB, 1 MiB ranges and whole objects, each compared byte for byte with the reference read.
func TestDF25Signed(t *testing.T) { df25SignedReads(t, df25Lanes, 1) }

// df25SignedReads is TestDF25Signed over the lanes of lanes, each sample count multiplied by scale.
func df25SignedReads(t *testing.T, lanesOf func() []b6Lane, scale int) {
	fx, c := os.Getenv("ZEROS3_B6_FX"), os.Getenv("ZEROS3_B6_CORPUS")
	if fx == "" || c == "" {
		t.Skip("set ZEROS3_B6_FX and ZEROS3_B6_CORPUS")
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "32")
	creds := Credentials{AccessKeyID: "AKIADF25SIGNEDREAD01", SecretAccessKey: "DF25SignedReadSecretKey0123456789abcdef"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	client := &http.Client{}
	for _, f := range df25Families(c) {
		if !b6Want("ZEROS3_B6_FAMILIES", f.name) {
			continue
		}
		key := f.puts[len(f.puts)-1].key
		want, err := os.ReadFile(f.puts[len(f.puts)-1].file)
		if err != nil {
			t.Fatal(err)
		}
		type lane struct {
			name string
			s    *Store
			url  string
			done func()
		}
		var lanes []lane
		for _, ln := range lanesOf() {
			dir := filepath.Join(fx, f.name, ln.name)
			if !b6Want("ZEROS3_B6_LANES", ln.name) {
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, ".b6-ready")); err != nil && ln.run != nil {
				continue
			}
			s, done := b6Open(t, dir)
			ts := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			lanes = append(lanes, lane{ln.name, s, ts.URL, func() { ts.Close(); done() }})
		}
		size := int64(len(want))
		read := func(l lane, off, n int64) (time.Duration, error) {
			req := mustSignedRequest(t, signer, http.MethodGet, l.url+"/b/"+key, nil)
			if n < size {
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+n-1))
			}
			t0 := time.Now()
			resp, err := client.Do(req)
			if err != nil {
				return 0, err
			}
			got, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			d := time.Since(t0)
			if err != nil || string(got) != string(want[off:off+n]) {
				return d, fmt.Errorf("status %d, inexact (%v)", resp.StatusCode, err)
			}
			return d, nil
		}
		rot := 0
		for _, m := range []struct {
			mode string
			n    int64
			k    int
		}{{"cold4k", 4 << 10, 24}, {"cold64k", 64 << 10, 12}, {"cold1m", 1 << 20, 6}, {"whole", size, 3}} {
			for i := range m.k * scale {
				n := min(m.n, size)
				off := int64((uint64(i)*0x9e3779b97f4a7c15 + uint64(len(m.mode))) % uint64(size-n+1))
				for k := range lanes {
					l := lanes[(k+rot)%len(lanes)]
					b5Purge(l.s)
					b5Drop()
					d, err := read(l, off, n)
					if err != nil {
						t.Fatalf("%s/%s %s %d+%d: %v", f.name, l.name, m.mode, off, n, err)
					}
					b6Emit(map[string]any{"kind": "signed", "family": f.name, "lane": l.name, "mode": m.mode, "off": off, "len": n, "us": d.Microseconds()})
				}
				rot++
			}
		}
		for _, l := range lanes {
			l.done()
		}
	}
}
