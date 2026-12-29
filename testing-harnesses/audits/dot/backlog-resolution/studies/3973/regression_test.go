package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type file3973 struct {
	name string
	body []byte
}

func TestBacklogNativeCrossHistoryCandidateReference3973(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	readZip := func(f *zip.File) []byte {
		r, e := f.Open()
		must(e)
		defer r.Close()
		b, e := io.ReadAll(r)
		must(e)
		return b
	}
	loadWheel := func(path string) []file3973 {
		z, e := zip.OpenReader(path)
		must(e)
		defer z.Close()
		rec := map[string][]string{}
		for _, f := range z.File {
			if strings.HasSuffix(f.Name, ".dist-info/RECORD") {
				r := csv.NewReader(strings.NewReader(string(readZip(f))))
				rows, e := r.ReadAll()
				must(e)
				for _, x := range rows {
					if len(x) != 3 {
						t.Fatal("record")
					}
					rec[x[0]] = x
				}
			}
		}
		var out []file3973
		for _, f := range z.File {
			if strings.HasPrefix(f.Name, "sqlalchemy/") && strings.HasSuffix(f.Name, ".py") {
				b := readZip(f)
				x := rec[f.Name]
				sum := sha256.Sum256(b)
				if len(x) != 3 || x[1] != "sha256="+base64.RawURLEncoding.EncodeToString(sum[:]) || x[2] != strconv.Itoa(len(b)) {
					t.Fatal("actual source verification")
				}
				out = append(out, file3973{f.Name, b})
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
		return out
	}
	type chunk struct {
		path     string
		h        [32]byte
		b        []byte
		features []uint64
	}
	toChunks := func(fs []file3973) []chunk {
		var out []chunk
		for _, f := range fs {
			b := f.body
			for len(b) > 0 {
				n := findCDCBoundary(b)
				if n <= 0 || n > len(b) {
					t.Fatal("boundary")
				}
				if n >= 1024 {
					v := b[:n]
					out = append(out, chunk{f.name, sha256.Sum256(v), v, authFeatures(v, 16)})
				}
				b = b[n:]
			}
		}
		return out
	}
	overlap := func(a, b []uint64) int {
		var n, i, j int
		for i < len(a) && j < len(b) {
			if a[i] == b[j] {
				n++
				i++
				j++
			} else if a[i] < b[j] {
				i++
			} else {
				j++
			}
		}
		return n
	}
	type scored struct {
		c     *chunk
		score int
	}
	top := func(target chunk, pool []chunk, limit int, pathOnly bool) []scored {
		var got []scored
		seen := map[[32]byte]bool{}
		for i := range pool {
			c := &pool[i]
			if c.h == target.h || pathOnly && c.path != target.path {
				continue
			}
			if seen[c.h] {
				continue
			}
			seen[c.h] = true
			n := overlap(target.features, c.features)
			if n > 0 {
				got = append(got, scored{c, n})
			}
		}
		sort.Slice(got, func(i, j int) bool {
			if got[i].score != got[j].score {
				return got[i].score > got[j].score
			}
			return string(got[i].c.h[:]) < string(got[j].c.h[:])
		})
		return got[:min(limit, len(got))]
	}
	price := func(c, target chunk) int {
		if sha256.Sum256(c.b) != c.h || sha256.Sum256(target.b) != target.h {
			t.Fatal("identity before price")
		}
		x, e := dwDcoreBuildIndex([][]byte{c.b}, dwDcoreDefaultParams())
		must(e)
		ops := x.Match(target.b)
		blob, refs, e := xdEncodeOps([]xdSrc{{c.h, c.b}}, xdFromDw(ops), target.b, 64<<10)
		must(e)
		h, more, e := xdParseHeader(blob)
		must(e)
		if more || h.sha != target.h || h.size != int64(len(target.b)) {
			t.Fatal("header")
		}
		if len(refs) > 1 || len(refs) == 1 && refs[0].sha != c.h {
			t.Fatal("base reference")
		}
		var rebuilt []byte
		for i, f := range h.frames {
			ops, e := xdDecodeFrame(&h, i, blob[f.poff:f.poff+f.plen])
			must(e)
			for _, o := range ops {
				if o.base >= 0 {
					if o.base != 0 || o.off < 0 || o.off+o.n > int64(len(c.b)) || len(o.res) != 0 {
						t.Fatal("copy")
					}
					rebuilt = append(rebuilt, c.b[o.off:o.off+o.n]...)
				} else {
					rebuilt = append(rebuilt, o.lit...)
				}
			}
		}
		if sha256.Sum256(rebuilt) != target.h || len(rebuilt) != len(target.b) {
			t.Fatal("exact encoded target")
		}
		return len(blob)
	}
	run := func(name string, versions [][]file3973) {
		var prior []chunk
		priorSeen := map[[32]byte]bool{}
		var sampled, eligible, both, baseCross, cbfWins, cbfLoss, lineWins int
		var baseBytes, cbfBytes, lineBytes, oracleBytes int64
		for i, fs := range versions {
			cur := toChunks(fs)
			seen := map[[32]byte]bool{}
			var candidates []int
			for j, x := range cur {
				if !priorSeen[x.h] && !seen[x.h] && i > 0 {
					candidates = append(candidates, j)
				}
				seen[x.h] = true
			}
			eligible += len(candidates)
			sort.Slice(candidates, func(a, b int) bool { return string(cur[candidates[a]].h[:]) < string(cur[candidates[b]].h[:]) })
			for _, j := range candidates[:min(16, len(candidates))] {
				tar := cur[j]
				cross := top(tar, prior, 3, false)
				intra := top(tar, cur[:j], 3, false)
				line := top(tar, prior, 1, true)
				if len(cross)+len(intra) == 0 {
					continue
				}
				sampled++
				if len(cross) > 0 && len(intra) > 0 {
					both++
				}
				var base, cbf, lin scored
				isCross := len(cross) > 0 && (len(intra) == 0 || cross[0].score > intra[0].score)
				if isCross {
					base = cross[0]
					baseCross++
				} else {
					base = intra[0]
				}
				if len(cross) > 0 {
					cbf = cross[0]
				} else {
					cbf = intra[0]
				}
				lin = cbf
				if len(line) > 0 {
					lin = line[0]
				}
				prices := map[[32]byte]int{}
				cost := func(v scored) int {
					if n, ok := prices[v.c.h]; ok {
						return n
					}
					n := price(*v.c, tar)
					prices[v.c.h] = n
					return n
				}
				a, b, c := cost(base), cost(cbf), cost(lin)
				best := min(a, b, c)
				for _, v := range append(append([]scored{}, cross...), intra...) {
					best = min(best, cost(v))
				}
				baseBytes += int64(a)
				cbfBytes += int64(b)
				lineBytes += int64(c)
				oracleBytes += int64(best)
				if b < a {
					cbfWins++
				} else if b > a {
					cbfLoss++
				}
				if c < a {
					lineWins++
				}
			}
			for _, x := range cur {
				if !priorSeen[x.h] {
					priorSeen[x.h] = true
					prior = append(prior, x)
				}
			}
		}
		if sampled == 0 {
			t.Fatal("no real candidates")
		}
		t.Logf("actual %s eligible=%d sampled=%d both=%d originalCross=%d baselineEnvelope=%d crossFirst=%d pathFirst=%d pricedOracle=%d crossWins=%d crossLosses=%d pathWins=%d", name, eligible, sampled, both, baseCross, baseBytes, cbfBytes, lineBytes, oracleBytes, cbfWins, cbfLoss, lineWins)
	}
	var vendor []struct{ File, SHA256 string }
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3972/out/vendor.json")
	must(e)
	must(json.Unmarshal(raw, &vendor))
	var sqlAlchemy [][]file3973
	for _, v := range vendor {
		p := filepath.Join(os.Getenv("ZS3973_WHEELS"), v.File)
		b, e := os.ReadFile(p)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA256 {
			t.Fatal("wheel SHA")
		}
		sqlAlchemy = append(sqlAlchemy, loadWheel(p))
	}
	run("SQLAlchemy chronological", sqlAlchemy)
	var db struct{ Files []struct{ File, SHA string } }
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3932/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &db))
	var sqlite [][]file3973
	for _, v := range db.Files {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS3973_SQLITE"), v.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA {
			t.Fatal("db SHA")
		}
		sqlite = append(sqlite, []file3973{{"database", b}})
	}
	run("SQLite chronological", sqlite)
}
