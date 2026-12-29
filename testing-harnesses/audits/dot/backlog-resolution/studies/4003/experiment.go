package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type layout struct {
	File, SHA, Codec             string
	Bytes, Target, Rows, Stripes int
	StripeCuts                   []int
	StreamSpans, ProjectionSpans [][2]int
}
type chunk struct {
	h      [32]byte
	off, n int
}
type stats struct {
	Codec, Mode                                                                                         string
	Target, Versions, References, Unique, UniqueBytes, ProjectionBytes, ProjectionReadBytes, LatestRefs int
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	if len(os.Args) != 3 {
		panic("dir,manifest")
	}
	b, e := os.ReadFile(os.Args[2])
	must(e)
	var files []layout
	must(json.Unmarshal(b, &files))
	groups := map[string][]layout{}
	for _, x := range files {
		k := fmt.Sprintf("%s-%d", x.Codec, x.Target)
		groups[k] = append(groups[k], x)
	}
	var result []stats
	for _, g := range groups {
		sort.Slice(g, func(i, j int) bool { return g[i].Rows < g[j].Rows })
		for _, mode := range []string{"native", "stripe", "large-stream16K", "large-stream64K", "all-streams"} {
			st := stats{Codec: g[0].Codec, Target: g[0].Target, Mode: mode, Versions: len(g)}
			seen := map[[32]byte]int{}
			for i, x := range g {
				data, e := os.ReadFile(filepath.Join(os.Args[1], x.File))
				must(e)
				if len(data) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(data)) != x.SHA {
					panic("source")
				}
				cuts := []int{0, len(data)}
				if mode != "native" {
					cuts = append(cuts, x.StripeCuts...)
				}
				threshold := 0
				if mode == "large-stream16K" {
					threshold = 16 << 10
				}
				if mode == "large-stream64K" {
					threshold = 64 << 10
				}
				if mode == "all-streams" || threshold > 0 {
					for _, s := range x.StreamSpans {
						if s[1] >= threshold {
							cuts = append(cuts, s[0], s[0]+s[1])
						}
					}
				}
				sort.Ints(cuts)
				var chunks []chunk
				off := 0
				for _, end := range cuts {
					if end < off {
						panic("order")
					}
					if end > len(data) {
						panic("bounds")
					}
					for off < end {
						n := findCDCBoundary(data[off:end])
						if n <= 0 || n > end-off {
							panic("cut")
						}
						h := sha256.Sum256(data[off : off+n])
						chunks = append(chunks, chunk{h, off, n})
						off += n
					}
				}
				if off != len(data) {
					panic("coverage")
				}
				for _, c := range chunks {
					if n, ok := seen[c.h]; ok && n != c.n {
						panic("length")
					}
					seen[c.h] = c.n
				}
				st.References += len(chunks)
				if i == len(g)-1 {
					st.LatestRefs = len(chunks)
				}
				selected := map[int]bool{}
				for _, s := range x.ProjectionSpans {
					st.ProjectionBytes += s[1]
					for i, c := range chunks {
						if c.off < s[0]+s[1] && c.off+c.n > s[0] {
							selected[i] = true
						}
					}
				}
				for i := range selected {
					st.ProjectionReadBytes += chunks[i].n
				}
			}
			st.Unique = len(seen)
			for _, n := range seen {
				st.UniqueBytes += n
			}
			result = append(result, st)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Codec != result[j].Codec {
			return result[i].Codec < result[j].Codec
		}
		if result[i].Target != result[j].Target {
			return result[i].Target < result[j].Target
		}
		return result[i].Mode < result[j].Mode
	})
	must(json.NewEncoder(os.Stdout).Encode(result))
}
