//go:build df30bench && df25bench && b6bench && b5locality && b1rangeexperiment

package main

// DF30 delta panel (not a regression test): the DF25 families plus objects above the windowed threshold,
// with DF30's ZW3 windowed records and demoted residual copies against the same default policy without
// them (noWindowCoding, noDemote: the DF29 engine's output). Environment as DF25 (ZEROS3_B6_FX,
// ZEROS3_B6_CORPUS, ZEROS3_B6_OUT, ZEROS3_B6_FAMILIES, ZEROS3_B6_LANES).
// See testing-harnesses/deep-frontier/DF30.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func df30Lanes() []b6Lane {
	run := func(prof string, df29, noNear bool) func(context.Context, *Store) (any, error) {
		return func(ctx context.Context, s *Store) (any, error) {
			p := OptimizePolicy{Profile: prof}
			p.Apply, p.noWindowCoding, p.noDemote, p.noNear = true, df29, df29, df29 || noNear
			return s.AuthorityOptimize(ctx, p)
		}
	}
	lanes := []b6Lane{{"cdc", nil, ""}}
	for _, prof := range []string{"mixed", "archive"} {
		lanes = append(lanes, b6Lane{"d29-" + prof, run(prof, true, false), ""}, b6Lane{"def-" + prof, run(prof, false, false), ""},
			b6Lane{"nn-" + prof, run(prof, false, true), ""}) // nn: DF30 without near seeds (frozen rules 1-4)
	}
	// canonical streams of gzip containers (opt-in, B8) with the DF30 engine: the admission economics
	lanes = append(lanes, b6Lane{"can-archive", func(ctx context.Context, s *Store) (any, error) {
		p := OptimizePolicy{Profile: "archive", Canonical: true}
		p.Apply = true
		return s.AuthorityOptimize(ctx, p)
	}, ""})
	return lanes
}

// df30Families: DF25's families; kube-elf joined dev when its pairs were opened for the demotion rule;
// gosrc-tar (132 MB, streamed) and tf-elf (89 MB) are held out until the rule is frozen; helm-elf and rg-elf
// are fresh holdout for rule 6 (near seeds).
func df30Families(c string) []b6Family {
	hist := func(name, key, pat string, vs ...string) b6Family {
		f := b6Family{name: name}
		for _, v := range vs {
			f.puts = append(f.puts, b6Put{key, filepath.Join(c, fmt.Sprintf(pat, v))})
		}
		return f
	}
	return append(df25Families(c),
		hist("kube-elf", "kubectl", "kubectl/kubectl-%s", "1.31.0", "1.31.1", "1.31.2", "1.31.3"),
		hist("gosrc-tar", "go.src.tar", "gosrc/go%s.src.tar", "1.23.0", "1.23.1", "1.23.2", "1.23.3"),
		hist("tf-elf", "terraform", "tf/terraform-%s", "1.9.0", "1.9.1", "1.9.2", "1.9.3"),
		// fresh holdout for near seeds (rule 6): a Go and a Rust executable family
		hist("helm-elf", "helm", "helm/helm-%s", "3.16.0", "3.16.1", "3.16.2", "3.16.3"),
		hist("rg-elf", "rg", "rg/rg-%s", "13.0.0", "14.0.3", "14.1.0", "14.1.1"))
}

func df30Campaign(t *testing.T, test func(*testing.T)) {
	b6FamilySet, b6LaneSet = df30Families, df30Lanes
	defer func() { b6FamilySet, b6LaneSet = b6Families, b6Lanes }()
	test(t)
}

func TestDF30Build(t *testing.T) { df30Campaign(t, TestB6Build) }
func TestDF30Lanes(t *testing.T) { df30Campaign(t, TestB6Lanes) }

// TestDF30Signed is DF25's signed cold-read panel over the DF30 lanes (4x DF25's samples).
func TestDF30Signed(t *testing.T) { df25SignedReads(t, df30Lanes, 4) }

// TestDF30SignedWindowed (lab; DF30_SIGNED=base:target,...; DF30_OUT=jsonl; ZEROS3_B5_COLD=1 as root drops the
// page cache before every read): each pair is stored as two keys and optimized (archive, oldest order) so
// that the target is the windowed delta the server reconstructs: ZW2 (the DF29 engine), ZW3 without near
// seeds, ZW3 (default). Signed GETs through the native S3 handler read it cold (read caches purged): 4 KiB,
// 64 KiB and 1 MiB ranges and whole, lanes rotated per sample; every body is compared with the target.
func TestDF30SignedWindowed(t *testing.T) {
	pairs := os.Getenv("DF30_SIGNED")
	if pairs == "" {
		t.Skip("DF30_SIGNED not set (lab panel)")
	}
	out := os.Stdout
	if p := os.Getenv("DF30_OUT"); p != "" {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		mustOK(t, err)
		defer f.Close()
		out = f
	}
	emit := func(row map[string]any) {
		b, _ := json.Marshal(row)
		out.Write(append(b, '\n'))
	}
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "32")
	creds := Credentials{AccessKeyID: "AKIADF30SIGNEDREAD01", SecretAccessKey: "DF30SignedReadSecretKey0123456789abcdef"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	client := &http.Client{}
	for _, pr := range strings.Split(pairs, ",") {
		bp, tp, _ := strings.Cut(pr, ":")
		base, err := os.ReadFile(bp)
		mustOK(t, err)
		want, err := os.ReadFile(tp)
		mustOK(t, err)
		name := filepath.Base(tp)
		type lane struct {
			name string
			l    *authLab
			url  string
		}
		var lanes []lane
		for _, v := range []struct {
			name       string
			zw2, nnear bool
		}{{"zw2", true, true}, {"zw3", false, true}, {"zw3n", false, false}} {
			l := newAuthLab(t)
			l.put("w/a", base)
			l.put("w/b", want)
			p := OptimizePolicy{Profile: "archive"}
			p.Apply, p.noWindowCoding, p.noDemote, p.noNear = true, v.zw2, v.zw2, v.nnear
			t0 := time.Now()
			rep := l.optimize(p)
			st, err := l.s.AuthorityStatus()
			mustOK(t, err)
			alloc, _ := allocStore(l.dir)
			var ms runtime.MemStats
			runtime.ReadMemStats(&ms)
			emit(map[string]any{"kind": "store", "pair": name, "lane": v.name, "optimize_s": time.Since(t0).Seconds(), "applied": rep.Applied,
				"by_form": st.ByForm, "record_bytes": st.RecordBytes, "allocated": alloc, "heap_sys": ms.HeapSys})
			ts := httptest.NewServer(NewServer(l.s, creds, "us-east-1"))
			defer ts.Close()
			lanes = append(lanes, lane{v.name, l, ts.URL})
		}
		size := int64(len(want))
		read := func(ln lane, off, n int64) (time.Duration, error) {
			req := mustSignedRequest(t, signer, http.MethodGet, ln.url+"/b/w/b", nil)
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
		}{{"cold4k", 4 << 10, 48}, {"cold64k", 64 << 10, 24}, {"cold1m", 1 << 20, 12}, {"whole", size, 4}} {
			for i := range m.k {
				n := min(m.n, size)
				off := int64((uint64(i)*0x9e3779b97f4a7c15 + uint64(len(m.mode))) % uint64(size-n+1))
				for k := range lanes {
					ln := lanes[(k+rot)%len(lanes)]
					b5Purge(ln.l.s)
					b5Drop()
					d, err := read(ln, off, n)
					if err != nil {
						t.Fatalf("%s/%s %s %d+%d: %v", name, ln.name, m.mode, off, n, err)
					}
					emit(map[string]any{"kind": "signed", "pair": name, "lane": ln.name, "mode": m.mode, "off": off, "len": n, "us": d.Microseconds()})
				}
				rot++
			}
		}
	}
}
