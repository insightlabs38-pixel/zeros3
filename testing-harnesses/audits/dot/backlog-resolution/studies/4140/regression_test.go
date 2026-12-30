package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Test-only physical layout study; none of this is an engine format.
type grp4140Member struct {
	group, off, size int
	hash             [32]byte
}
type grp4140Record struct {
	header              []byte
	core, cases         int
	canonical, original [32]byte
	runs                []FASTAFileLineRun
}

func TestBacklogNativeFastaGrouped4140(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	load := func(name, want string) []byte {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4140_INPUT"), name))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != want {
			t.Fatal("fixture SHA")
		}
		r, e := gzip.NewReader(bytes.NewReader(b))
		must(e)
		p, e := io.ReadAll(r)
		must(e)
		must(r.Close())
		return p
	}
	raw := load("est.fa.gz", "c6ee26ee0dd0a6b7d7e35cf398cce7766a3195d959804ea5307ca62a8466bbea")
	other := load("mrna.fa.gz", "d0bb73c96dea398d01af6e6aec7947b12cc0de49d826ad4faa249f88f668e1b1")
	for _, input := range []struct {
		name    string
		data    []byte
		records int
	}{{"mrna", other, 474}, {"est", raw, 34915}} {
		for _, target := range []int{64 << 10, 256 << 10, 1 << 20} {
			t.Run(fmt.Sprintf("%s/%d", input.name, target), func(t *testing.T) {
				start := time.Now()
				var groups [][]byte
				var members []grp4140Member
				var records []grp4140Record
				seen := map[[32]byte]int{}
				add := func(p []byte) int {
					if len(p) == 0 {
						return 0
					}
					h := sha256.Sum256(p)
					if i, ok := seen[h]; ok {
						return i
					}
					if len(groups) == 0 || len(groups[len(groups)-1])+len(p) > target {
						groups = append(groups, nil)
					}
					g := len(groups) - 1
					off := len(groups[g])
					groups[g] = append(groups[g], p...)
					members = append(members, grp4140Member{g, off, len(p), h})
					i := len(members)
					seen[h] = i
					return i
				}
				expected := sha256.Sum256(input.data)
				n, _, e := parseExactFASTAFile(context.Background(), FASTAFileImportSource{input.name, bytes.NewReader(input.data), int64(len(input.data)), expected}, 4<<20, 1<<20, 40000, 160000, func(h, b []byte, q []FASTAFileLineRun) error {
					enc, e := EncodeExactFASTARecord(b, 4<<20)
					if e != nil {
						return e
					}
					records = append(records, grp4140Record{h, add(enc.Core), add(enc.Case), enc.CoreSHA, enc.OriginalSHA, q})
					return nil
				})
				must(e)
				if n != input.records {
					t.Fatal("record count")
				}
				// Explicit compact dictionary and header/run layout, no inferred body SHA.
				wire := []byte("G4140")
				u := func(n int) { wire = binary.AppendUvarint(wire, uint64(n)) }
				u(len(groups))
				for _, g := range groups {
					u(len(g))
				}
				u(len(members))
				for _, m := range members {
					u(m.group)
					u(m.off)
					u(m.size)
					wire = append(wire, m.hash[:]...)
				}
				u(len(records))
				for _, r := range records {
					u(len(r.header))
					wire = append(wire, r.header...)
					u(r.core)
					u(r.cases)
					wire = append(wire, r.canonical[:]...)
					if r.cases != 0 {
						wire = append(wire, r.original[:]...)
					}
					u(len(r.runs))
					for _, q := range r.runs {
						u(int(q.LineBytes))
						u(int(q.Count))
						u(len(q.Ending))
						wire = append(wire, q.Ending...)
					}
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				must(e)
				w, e := s.fileTreeNew()
				must(e)
				put := func(name string, p []byte) { op := FileTreeOp{Op: "put", Path: name, Data: p}; must(w.Apply(&op)) }
				name := func(i int) string { return fmt.Sprintf("/g-%08d", i) }
				total := 0
				for i, g := range groups {
					put(name(i), g)
					total += len(g)
				}
				put("/layout", wire)
				root, e := w.Commit()
				must(e)
				must(w.Close())
				s.sealSegments()
				must(s.Close())
				publish := time.Since(start)
				var allocated int64
				must(filepath.Walk(dir, func(_ string, i os.FileInfo, e error) error {
					if e != nil {
						return e
					}
					if st, ok := i.Sys().(*syscall.Stat_t); ok {
						allocated += st.Blocks * 512
					}
					return nil
				}))
				wireSHA := sha256.Sum256(wire)
				groupCount, memberCount := len(groups), len(members)
				groups = nil
				members = nil
				records = nil
				seen = nil
				s, e = OpenStore(dir)
				must(e)
				defer s.Close()
				rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				defer rd.Close()
				f, e := rd.Open("/layout")
				must(e)
				wire, e = io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				if sha256.Sum256(wire) != wireSHA || string(wire[:5]) != "G4140" {
					t.Fatal("layout proof")
				}
				p := wire[5:]
				read := func() int {
					v, k := binary.Uvarint(p)
					if k <= 0 || v > uint64(len(wire))+uint64(total) {
						t.Fatal("layout varint")
					}
					p = p[k:]
					return int(v)
				}
				take := func(n int) []byte {
					if n < 0 || n > len(p) {
						t.Fatal("layout extent")
					}
					b := p[:n]
					p = p[n:]
					return b
				}
				ng := read()
				if ng != groupCount {
					t.Fatal("group count")
				}
				files := make([]*FileTreeFileReader, ng)
				for i := range files {
					size := read()
					files[i], e = rd.Open(name(i))
					must(e)
					if files[i].Info.Size != int64(size) {
						t.Fatal("group size")
					}
				}
				nm := read()
				if nm != memberCount {
					t.Fatal("member count")
				}
				members = make([]grp4140Member, nm)
				for i := range members {
					m := &members[i]
					m.group = read()
					m.off = read()
					m.size = read()
					copy(m.hash[:], take(32))
					if m.group >= ng || m.size <= 0 || int64(m.off) > files[m.group].Info.Size-int64(m.size) {
						t.Fatal("member range")
					}
				}
				nr := read()
				if nr != input.records {
					t.Fatal("record directory count")
				}
				records = make([]grp4140Record, nr)
				for i := range records {
					r := &records[i]
					r.header = take(read())
					r.core = read()
					r.cases = read()
					if r.core <= 0 || r.core > nm || r.cases > nm {
						t.Fatal("member ID")
					}
					copy(r.canonical[:], take(32))
					r.original = r.canonical
					if r.cases != 0 {
						copy(r.original[:], take(32))
					}
					runs := read()
					for j := 0; j < runs; j++ {
						r.runs = append(r.runs, FASTAFileLineRun{int64(read()), int64(read()), string(take(read()))})
					}
				}
				if len(p) != 0 {
					t.Fatal("layout residue")
				}
				offsets := make([]int, len(records)+1)
				for i, r := range records {
					offsets[i+1] = offsets[i] + len(r.header)
					for _, q := range r.runs {
						offsets[i+1] += int(q.Count) * (int(q.LineBytes) + len(q.Ending))
					}
				}
				if offsets[len(records)] != len(input.data) {
					t.Fatal("source geometry")
				}
				// Two actual native access modes; count logical ReaderAt bytes, not host I/O.
				for _, cached := range []bool{false, true} {
					var logical, opens int64
					last := -1
					var cache []byte
					member := func(i int) []byte {
						if i == 0 {
							return nil
						}
						m := members[i-1]
						var b []byte
						if cached {
							if last != m.group {
								cache = make([]byte, files[m.group].Info.Size)
								nn, e := files[m.group].ReadAt(cache, 0)
								must(e)
								if nn != len(cache) {
									t.Fatal("group short")
								}
								logical += int64(nn)
								opens++
								last = m.group
							}
							b = cache[m.off : m.off+m.size]
						} else {
							b = make([]byte, m.size)
							nn, e := files[m.group].ReadAt(b, int64(m.off))
							must(e)
							if nn != len(b) {
								t.Fatal("member short")
							}
							logical += int64(nn)
							opens++
						}
						if sha256.Sum256(b) != m.hash {
							t.Fatal("member wire hash")
						}
						return b
					}
					decode := func(r grp4140Record) []byte {
						a := bytes.Clone(member(r.core))
						b := member(r.cases)
						v, e := DecodeExactFASTARecord(a, b, r.canonical, r.original, 4<<20)
						must(e)
						return v
					}
					began := time.Now()
					h := sha256.New()
					fullRecords := len(records)
					if cached {
						projected, lastGroup := int64(0), -1
						for i, r := range records {
							for _, id := range []int{r.core, r.cases} {
								if id != 0 {
									g := members[id-1].group
									if g != lastGroup {
										projected += files[g].Info.Size
										lastGroup = g
									}
								}
							}
							if projected > 256<<20 && fullRecords == len(records) {
								fullRecords = i
							}
						}
						t.Logf("cached projection whole logical=%d actual prefix records=%d", projected, fullRecords)
					}
					for _, r := range records[:fullRecords] {
						body := decode(r)
						h.Write(r.header)
						off := 0
						for _, q := range r.runs {
							for j := int64(0); j < q.Count; j++ {
								k := int(q.LineBytes)
								h.Write(body[off : off+k])
								h.Write([]byte(q.Ending))
								off += k
							}
						}
						if off != len(body) {
							t.Fatal("body extent")
						}
					}
					prefixSHA := sha256.Sum256(input.data[:offsets[fullRecords]])
					if !bytes.Equal(h.Sum(nil), prefixSHA[:]) {
						t.Fatal("whole exact")
					}
					fullNS, fullBytes, fullCalls := time.Since(began).Nanoseconds(), logical, opens
					last = -1
					cache = nil
					logical = 0
					opens = 0
					began = time.Now()
					rng := rand.New(rand.NewSource(4140))
					selected := 0
					for i := 0; i < 512; i++ {
						if cached && logical >= 128<<20 {
							break
						}
						selected++
						idx := rng.Intn(len(records))
						r := records[idx]
						body := decode(r)
						var b bytes.Buffer
						b.Write(r.header)
						off := 0
						for _, q := range r.runs {
							for j := int64(0); j < q.Count; j++ {
								k := int(q.LineBytes)
								b.Write(body[off : off+k])
								b.WriteString(q.Ending)
								off += k
							}
						}
						if !bytes.Equal(b.Bytes(), input.data[offsets[idx]:offsets[idx+1]]) {
							t.Fatal("selected exact")
						}
					}
					t.Logf("actual %s records=%d target=%d groups=%d members=%d groupBytes=%d layoutBytes=%d allocated=%d publishNS=%d cached=%t verifiedPrefixRecords=%d selectedRecords=%d prefixNS=%d fullLogical=%d fullCalls=%d selectedNS=%d selectedLogical=%d selectedCalls=%d", input.name, len(records), target, ng, nm, total, len(wire), allocated, publish.Nanoseconds(), cached, fullRecords, selected, fullNS, fullBytes, fullCalls, time.Since(began).Nanoseconds(), logical, opens)
				}
			})
		}
	}
}
