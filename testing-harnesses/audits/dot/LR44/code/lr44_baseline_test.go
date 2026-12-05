package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func l44SourceHoldout(t testing.TB) m71Case {
	t.Helper()
	root := filepath.Join(runtime.GOROOT(), "src", "cmd", "compile", "internal")
	var paths []string
	e := filepath.WalkDir(root, func(path string, de os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !de.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			paths = append(paths, path)
		}
		return nil
	})
	m71OK(t, e)
	slices.Sort(paths)
	var input bytes.Buffer
	for _, path := range paths {
		if input.Len() >= 1<<20 {
			break
		}
		read, e := os.ReadFile(path)
		m71OK(t, e)
		input.Write(read[:min(1<<20-input.Len(), len(read))])
	}
	if input.Len() < 512<<10 {
		t.Fatal("toolchain source holdout too small")
	}
	base := m71Gzip(t, input.Bytes(), 8192)
	raw := bytes.Clone(input.Bytes())
	for i := 7001; i < len(raw); i += 32713 {
		raw[i] ^= 1
	}
	target := m71Gzip(t, raw, 8192)
	s := &m71Store{p: make(map[[32]byte][]byte)}
	parts := m71Members(s, base, 16<<10)
	wire, closure, st, e := compileDeflateTranslation(t.Context(), base, target, "relative", parts, s.add)
	m71OK(t, e)
	rep := &repObject{Kind: repKindDeflateTranslate, Size: int64(len(target)), Members: closure, Recipe: wire}
	plan, e := parseDeflateTranslate(wire)
	m71OK(t, e)
	return m71Bind(t, s, rep, plan, target, st.PlannedBlocks)
}
func l44Case(t testing.TB, name string) m71Case {
	switch name {
	case "few":
		return m71Synthetic(t, 64)
	case "medium":
		return m71Synthetic(t, 512)
	case "many":
		return m71Synthetic(t, 3072)
	case "exact":
		return m71Fixture(t, "log", "exact", 16384)
	case "relative":
		return m71Fixture(t, "log", "relative", 16384)
	case "gofmt":
		return m71Fixture(t, "gofmt", "exact", 16384)
	case "go-source":
		return l44SourceHoldout(t)
	default:
		t.Fatal("unknown case")
		return m71Case{}
	}
}

var l44Cases = []string{"few", "medium", "many", "exact", "relative", "gofmt", "go-source"}

func l44Log(t testing.TB, v any) {
	j, e := json.Marshal(v)
	m71OK(t, e)
	t.Log(string(j))
}
func TestLR44Baseline(t *testing.T) {
	for _, name := range l44Cases {
		t.Run(name, func(t *testing.T) {
			x := l44Case(t, name)
			wire := x.call.Rep.Recipe
			plain, e := xdInflate(wire[5:], 4<<20)
			m71OK(t, e)
			var fields map[string]json.RawMessage
			m71OK(t, json.Unmarshal(plain, &fields))
			ff := map[string]int{}
			for k, v := range fields {
				ff[k] = len(v)
			}
			var frames []map[string]json.RawMessage
			m71OK(t, json.Unmarshal(fields["Frames"], &frames))
			fromFrames := map[string]int{}
			var programs, out [][32]byte
			var ent int64
			for i, r := range frames {
				for k, v := range r {
					fromFrames[k] += len(v)
				}
				f := x.plan.index.Frames[i]
				programs = append(programs, f.Program)
				out = append(out, f.Sum)
			}
			eq := 0
			for i, v := range programs {
				if v == out[i] {
					eq++
				}
			}
			seen := make(map[[32]byte]struct{})
			for _, v := range append(programs, out...) {
				seen[v] = struct{}{}
			}
			for _, r := range x.call.Rep.Members {
				ent += r.Size
			}
			blob, e := x.call.Rep.marshal()
			m71OK(t, e)
			l44Log(t, map[string]any{"type": "baseline", "name": name, "frames": len(frames), "translated": x.nonRaw,
				"members": len(x.call.Rep.Members), "expanded_B": len(plain), "recipe_B": len(wire), "rep_B": len(blob),
				"pack_price_B": packPriceLen(blob) + packRecordBytes, "members_logical_B": ent, "source_tables": len(x.plan.index.SourceTables),
				"same_program_output": eq, "unique_frame_digests": len(seen), "fields_B": ff, "frame_fields_B": fromFrames,
				"recipe_sha256": fmt.Sprintf("%x", sha256.Sum256(wire)), "target_sha256": fmt.Sprintf("%x", sha256.Sum256(x.target))})
		})
	}
}
func BenchmarkLR44Baseline(b *testing.B) {
	for _, name := range l44Cases {
		b.Run(name, func(b *testing.B) {
			x := l44Case(b, name)
			wire := x.call.Rep.Recipe
			plain, e := xdInflate(wire[5:], 4<<20)
			m71OK(b, e)
			for _, stage := range []string{"inflate", "json", "verified-plan", "cold-128", "warm-128"} {
				b.Run(stage, func(b *testing.B) {
					b.ReportAllocs()
					p := len(x.target)/2 - 13
					var w bytes.Buffer
					for b.Loop() {
						switch stage {
						case "inflate":
							raw, e := xdInflate(wire[5:], 4<<20)
							m71OK(b, e)
							if len(raw) != len(plain) {
								b.Fatal("expanded recipe length differs")
							}
						case "json":
							var idx translateIndex
							m71OK(b, json.Unmarshal(plain, &idx))
							if idx.Size != len(x.target) {
								b.Fatal("recipe parse size")
							}
						case "verified-plan":
							y, e := parseDeflateTranslate(wire)
							m71OK(b, e)
							if y.index.Root != x.plan.index.Root {
								b.Fatal("recipe parse root")
							}
						case "cold-128":
							// Use no shared parsed-plan cache, but preserve the verified
							// manifest and exact member hashing.
							cache := x.call.env.Cache
							x.call.env.Cache = nil
							x.read(b, p, 128, &w)
							x.call.env.Cache = cache
						case "warm-128":
							x.read(b, p, 128, &w)
						}
					}
				})
			}
		})
	}
}
