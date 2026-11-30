//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"sync"
	"testing"
	"time"
)

func df10Inputs(t *testing.T, family string) []df0Object {
	t.Helper()
	var root string
	var names []string
	switch family {
	case "curl":
		root, names = os.Getenv("ZEROS3_DF10_DF0"), []string{"curl-8.10.0.tar.gz", "curl-8.10.1.tar.gz", "curl-8.11.0.tar.gz"}
	case "lua":
		root, names = os.Getenv("ZEROS3_DF10_DF0"), []string{"lua-5.4.6.tar.gz", "lua-5.4.7.tar.gz", "lua-5.4.8.tar.gz"}
	case "nginx":
		root, names = os.Getenv("ZEROS3_DF10_DF0"), []string{"nginx-1.27.2.tar.gz", "nginx-1.27.3.tar.gz"}
	case "libiconv":
		return df9FixtureObjects(t, os.Getenv("ZEROS3_DF10_DF9"), "confirmation")[family]
	default:
		t.Fatalf("unknown fixture family %s", family)
	}
	if root == "" {
		t.Skip("set ZEROS3_DF10_DF0")
	}
	var objects []df0Object
	for i, name := range names {
		wire, err := os.ReadFile(filepath.Join(root, name))
		mustOK(t, err)
		df0Log(t, "DF10_INPUT", map[string]any{"name": name, "bytes": len(wire), "sha256": fmt.Sprintf("%x", sha256.Sum256(wire))})
		objects = append(objects, df0Object{key: fmt.Sprintf("version/%02d", i), raw: wire})
	}
	return objects
}

func df10Seed(t *testing.T, family, lane string, objects []df0Object) *authLab {
	t.Helper()
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	switch lane {
	case "archive", "mixed":
		p := df3Policy("archive-joint-read")
		if lane == "archive" {
			p.ReadWeight, p.WholeWeight = 0, 0
		} else {
			p = df3Policy("joint-read")
		}
		df3Optimize(t, l, family, lane, "visible", p)
	case "gf2", "dense", "relative":
		mode := map[string]string{"gf2": "bitpatch", "dense": "distance-corrected", "relative": "relative"}[lane]
		for i, o := range objects[1:] {
			b := objects[0]
			if lane != "relative" {
				b = objects[i]
			}
			c, err := prepareCompiledAuthority(ctx, l.man(b.key), l.man(o.key), b.raw, o.raw, mode)
			if err != nil {
				df0Log(t, "DF10_REFUSAL", map[string]any{"family": family, "lane": lane, "key": o.key, "error": err.Error()})
				continue
			}
			recs, _, err := df9StageProve(ctx, l, []*compiledAuthCandidate{c})
			mustOK(t, err)
			mustOK(t, l.s.authPublish(recs[0]))
		}
	case "detached":
		c, err := prepareDetachedDeflate(ctx, df8DetachedInputs(l, objects))
		mustOK(t, err)
		recs, _, err := df9StageProve(ctx, l, c)
		mustOK(t, err)
		for _, r := range recs {
			mustOK(t, l.s.authPublish(r))
		}
	case "cdc":
	default:
		t.Fatal("unknown DF10 lane")
	}
	_, err := l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
	mustOK(t, err)
	l.offline(func() {})
	l.verifyOK("DF10 exact store")
	df8ControlReceipt(t, l, family, lane, "visible", len(objects), objects[len(objects)-1])
	return l
}

func df10Profiles(t *testing.T, l *authLab, family, lane, dir string, target df0Object) {
	t.Helper()
	for _, class := range []string{"range4", "range64", "whole"} {
		n, repeats := 4096, 32
		if class == "range64" {
			n = 65536
			repeats = 16
		}
		if class == "whole" {
			n, repeats = len(target.raw), 6
		}
		n = min(n, len(target.raw))
		if lane != "archive" {
			repeats *= 2
		}
		qs := make([]df0Query, repeats)
		for i := range qs {
			qs[i] = df0Query{kind: class, n: n, off: (len(target.raw) - n) * i / max(1, repeats-1)}
		}
		var mu sync.Mutex
		var records, logical, stored, sourceCount int64
		var codec repCodecTrace
		f, err := os.Create(filepath.Join(dir, family+"-"+lane+"-"+class+".cpu"))
		mustOK(t, err)
		runtime.GC()
		mustOK(t, pprof.StartCPUProfile(f))
		repSourceObserver = func(s repReadStats, c repCodecTrace) {
			mu.Lock()
			defer mu.Unlock()
			records += s.Chunks
			logical += s.LogicalBytes
			stored += s.StoredBytes
			sourceCount++
			codec.add(c)
		}
		row := df8MeasuredSigned(t, l, target, qs, nil)
		repSourceObserver = nil
		pprof.StopCPUProfile()
		mustOK(t, f.Close())
		row["family"], row["lane"], row["class"] = family, lane, class
		row["source_records"], row["logical_record_bytes"], row["stored_record_bytes"] = records, logical, stored
		row["sources"], row["codec_trace"] = sourceCount, codec
		df0Log(t, "DF10_PROFILE", row)
	}
}

func TestDF10IncumbentProfile(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF10_PROFILES")
	if dir == "" {
		t.Skip("set ZEROS3_DF10_PROFILES")
	}
	mustOK(t, os.MkdirAll(dir, 0700))
	t.Setenv("ZEROS3_DF8_HEAP", "1")
	for _, family := range []string{"lua", "curl", "nginx", "libiconv"} {
		t.Run(family, func(t *testing.T) {
			objects := df10Inputs(t, family)
			for _, lane := range []string{"archive", "relative", "dense", "gf2", "cdc", "mixed", "detached"} {
				t.Run(lane, func(t *testing.T) {
					l := df10Seed(t, family, lane, objects)
					df10Profiles(t, l, family, lane, dir, objects[len(objects)-1])
				})
			}
		})
	}
}

func TestDF10ArchiveScheduleProfile(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF10_PROFILES")
	if dir == "" {
		t.Skip("set ZEROS3_DF10_PROFILES")
	}
	mustOK(t, os.MkdirAll(dir, 0700))
	for _, family := range []string{"lua", "libiconv"} {
		t.Run(family, func(t *testing.T) {
			objects := df10Inputs(t, family)
			l := df10Seed(t, family, "archive", objects)
			target := objects[len(objects)-1]
			for round := 0; round < 2; round++ {
				modes := []string{"0", "1"}
				if round == 1 {
					slices.Reverse(modes)
				}
				for _, mode := range modes {
					t.Setenv("ZEROS3_GZIP_SEQUENTIAL", mode)
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-schedule-%d-%s.cpu", family, round, mode)))
					mustOK(t, err)
					mustOK(t, pprof.StartCPUProfile(f))
					qs := make([]df0Query, 4)
					for i := range qs {
						qs[i] = df0Query{kind: "whole"}
					}
					row := df8MeasuredSigned(t, l, target, qs, nil)
					pprof.StopCPUProfile()
					mustOK(t, f.Close())
					row["family"], row["round"], row["sequential"] = family, round, mode
					df0Log(t, "DF10_ARCHIVE_SCHEDULE", row)
				}
			}
		})
	}
}

func TestDF10ExactChainDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(871713))
	const size = 96000
	for _, profile := range repIRProfiles {
		t.Run(profile.Name, func(t *testing.T) {
			for _, strategy := range []repIRChainMode{repIRChainPrefix, repIRChainDense} {
				for variant := range 5 {
					plain := make([]byte, size)
					for i := range plain {
						switch variant {
						case 0:
							plain[i] = byte(rng.Intn(256))
						case 1:
							plain[i] = byte(rng.Intn(8))
						case 2:
							plain[i] = byte(i % 31)
						case 3:
							plain[i] = byte(i%3 + i/141%2)
						case 4:
							if i > 258 && rng.Intn(4) != 0 {
								plain[i] = plain[i-251]
							} else {
								plain[i] = byte(rng.Intn(128))
							}
						}
					}
					base := repIRnewWindowMode(plain, 19000, len(plain)-19000, &profile, repIRChainLegacy)
					fast := repIRnewWindowMode(plain, 19000, len(plain)-19000, &profile, strategy)
					base.budget, fast.budget = 1<<60, 1<<60
					for pos := 19000; pos < len(plain); {
						capLen := min(258, len(plain)-pos)
						a, al, ao := base.search(pos, capLen)
						b, bl, bo := fast.search(pos, capLen)
						if al != bl || ao != bo || !slices.Equal(a, b) || base.work > fast.work {
							t.Fatalf("variant %d pos %d old=%v/%d/%t (%d) new=%v/%d/%t (%d)", variant, pos, a, al, ao, base.work, b, bl, bo, fast.work)
						}
						if profile.Lazy && pos+1 < len(plain) && al > 0 {
							x, xl, xok := base.search(pos+1, min(258, len(plain)-pos-1))
							y, yl, yok := fast.search(pos+1, min(258, len(plain)-pos-1))
							if xl != yl || xok != yok || !slices.Equal(x, y) || base.work > fast.work {
								t.Fatalf("lazy divergence at %d", pos)
							}
						}
						if al >= 3 && rng.Intn(2) == 0 {
							base.afterMatch(pos, al)
							fast.afterMatch(pos, al)
							pos += al
						} else {
							pos++
						}
					}
					base.release()
					fast.release()
				}
			}
		})
	}
}

func TestDF10ArchiveExactExperiment(t *testing.T) {
	for _, family := range []string{"lua", "curl", "libiconv"} {
		t.Run(family, func(t *testing.T) {
			objects := df10Inputs(t, family)
			l := df10Seed(t, family, "archive", objects)
			target := objects[len(objects)-1]
			for round := range 2 {
				variant := "dense"
				if os.Getenv("ZEROS3_DF10_TRIAL") == "prefix" {
					variant = "exact"
				}
				modes := []string{"legacy", variant}
				if round == 1 {
					slices.Reverse(modes)
				}
				for _, mode := range modes {
					t.Setenv("ZEROS3_ARCHIVE_EXACT_CHAINS", map[string]string{"legacy": "0", "exact": "1", "dense": "dense"}[mode])
					for _, class := range []string{"range4", "range64", "whole"} {
						n, repeats := 4096, 24
						if class == "range64" {
							n, repeats = 65536, 12
						}
						if class == "whole" {
							n, repeats = len(target.raw), 3
						}
						qs := make([]df0Query, repeats)
						n = min(n, len(target.raw))
						for i := range qs {
							qs[i] = df0Query{kind: class, n: n, off: (len(target.raw) - n) * i / max(1, repeats-1)}
						}
						if round == 1 {
							slices.Reverse(qs)
						}
						runtime.GC()
						row := df0SignedRun(t, l, target, qs, 1, false)
						row["family"], row["round"], row["class"], row["mode"] = family, round, class, mode
						df0Log(t, "DF10_ARCHIVE_EXACT", row)
					}
				}
			}
		})
	}
}

func TestDF10TranslationExperiment(t *testing.T) {
	for _, family := range []string{"lua", "curl", "nginx"} {
		t.Run(family, func(t *testing.T) {
			objects := df10Inputs(t, family)
			l := df10Seed(t, family, "relative", objects)
			target := objects[len(objects)-1]
			for round := range 2 {
				modes := []string{"legacy", "bulk", "fused"}
				if round == 1 {
					slices.Reverse(modes)
				}
				for _, mode := range modes {
					t.Setenv("ZEROS3_TRANSLATE_TRANSITION", mode)
					qs := df0Queries(len(target.raw), 48, 530008)
					qs = slices.DeleteFunc(qs, func(q df0Query) bool { return q.kind == "put" })
					if round == 1 {
						slices.Reverse(qs)
					}
					runtime.GC()
					row := df0SignedRun(t, l, target, qs, 1, false)
					row["family"], row["round"], row["mode"] = family, round, mode
					df0Log(t, "DF10_TRANSLATE", row)
				}
			}
		})
	}
}

func df10ArchiveGeometry(t *testing.T, l *authLab, obj df0Object) map[string]any {
	t.Helper()
	rec, err := l.s.authLoad(sha256.Sum256(obj.raw))
	mustOK(t, err)
	geometry := make(map[string]any)
	if rec == nil || rec.Form != authFormRep {
		return geometry
	}
	geometry["root"] = fmt.Sprintf("%x", rec.Root.Rep)
	src := l.s.newRepSource(rec.Root.Descs, nil)
	defer src.close()
	body := &authRepBody{rec: rec, c: l.s.newAuthCtx(), depth: 1}
	defer body.c.close()
	env := body.env(src, nil)
	call, err := env.open(rec.Root.Rep)
	mustOK(t, err)
	geometry["kind"] = call.Rep.Kind
	if call.Rep.Kind != repKindGzip {
		return geometry
	}
	g, err := gzipRecipe(call.Rep)
	mustOK(t, err)
	start := fb13CPU()
	z, err := newGzSeek(call, g)
	mustOK(t, err)
	geometry["index_cpu_ns"] = (fb13CPU() - start).Nanoseconds()
	if z == nil {
		return geometry
	}
	pred := 0
	maxUnits := 0
	for i, b := range z.sk.Blocks {
		if b.Pred {
			pred++
			end, _ := slices.BinarySearch(z.utok, z.btok[i+1])
			first, hit := slices.BinarySearch(z.utok, z.btok[i])
			if !hit {
				first = max(0, first-1)
			}
			maxUnits = max(maxUnits, end-first)
		}
	}
	profiles := make(map[string]int)
	for _, u := range z.units {
		data, err := u.bytes(call)
		mustOK(t, err)
		if len(data) > 0 && int(data[0]>>4) < len(repIRProfiles) {
			profiles[repIRProfiles[data[0]>>4].Name]++
		}
	}
	geometry["blocks"], geometry["units"], geometry["predicted_blocks"] = len(z.sk.Blocks), len(z.units), pred
	geometry["max_units_per_predicted_block"], geometry["profiles"] = maxUnits, profiles
	return geometry
}

func TestDF10ArchiveAdvanced(t *testing.T) {
	for _, family := range []string{"lua", "curl", "libiconv"} {
		t.Run(family, func(t *testing.T) {
			objects := df10Inputs(t, family)
			l := df10Seed(t, family, "archive", objects)
			target := objects[len(objects)-1]
			info := df10ArchiveGeometry(t, l, target)
			info["family"] = family
			df0Log(t, "DF10_ARCHIVE_GEOMETRY", info)
			for round := range 2 {
				modes := []string{"legacy", "dense", "shared", "reuse", "sequential"}
				if round == 1 {
					slices.Reverse(modes)
				}
				for _, mode := range modes {
					t.Setenv("ZEROS3_ARCHIVE_EXACT_CHAINS", mode)
					t.Setenv("ZEROS3_ARCHIVE_BLOCK_REUSE", map[string]string{"reuse": "1"}[mode])
					t.Setenv("ZEROS3_GZIP_SEQUENTIAL", map[string]string{"sequential": "1"}[mode])
					for _, class := range []string{"range64", "whole"} {
						if mode == "sequential" && class == "range64" {
							continue
						}
						n, repeats := 65536, 8
						if class == "whole" {
							n, repeats = len(target.raw), 2
						}
						qs := make([]df0Query, repeats)
						n = min(n, len(target.raw))
						for i := range qs {
							qs[i] = df0Query{kind: class, n: n, off: (len(target.raw) - n) * i / max(1, repeats-1)}
						}
						if round == 1 {
							slices.Reverse(qs)
						}
						runtime.GC()
						row := df0SignedRun(t, l, target, qs, 1, false)
						row["family"], row["round"], row["class"], row["mode"] = family, round, class, mode
						df0Log(t, "DF10_ARCHIVE_ADVANCED", row)
					}
				}
			}
		})
	}
}
