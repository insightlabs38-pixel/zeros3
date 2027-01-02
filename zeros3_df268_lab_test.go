//go:build df268lab

package main

// Lab of DF268: the same JSON documents as documents, as text in an opaque field, and as typed rows with the rest as text.
//   DOC_LAB=DIR (gh.jsonl, gh2.jsonl, npm-*.json) go test -tags df268lab -run TestDF268Lab -v

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func lab8Disk(dir string) (n int64) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}

func lab8CPU() time.Duration {
	var u syscall.Rusage
	syscall.Getrusage(0, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

// lab8Peak runs fn and says what it took; the peak is of live heap over what was there before, sampled each millisecond with an eager collector.
func lab8Peak(fn func()) (wall, cpu time.Duration, peak int64) {
	runtime.GC()
	defer debug.SetGCPercent(debug.SetGCPercent(20))
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	base := int64(m.HeapAlloc)
	stop, done := make(chan bool), make(chan bool)
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			case <-time.After(time.Millisecond):
				var m runtime.MemStats
				runtime.ReadMemStats(&m)
				peak = max(peak, int64(m.HeapAlloc)-base)
			}
		}
	}()
	c, t := lab8CPU(), time.Now()
	fn()
	wall, cpu = time.Since(t), lab8CPU()-c
	close(stop)
	<-done
	return wall, cpu, peak
}

func lab8Q(l []time.Duration) string {
	slices.Sort(l)
	return fmt.Sprintf("p50 %v p95 %v", l[len(l)/2].Round(100), l[len(l)*95/100].Round(100))
}

type lab8Arm struct {
	name   string
	schema string
	row    func(key int, text []byte) json.RawMessage
	login  func(r *TypedRow) string // actor.login, out of the fields that project names
	fields []string
}

func lab8Arms() []lab8Arm {
	std := func(b []byte) string {
		v := struct{ Actor struct{ Login string } }{}
		must2(0, json.Unmarshal(b, &v))
		return v.Actor.Login
	}
	path := must2(ParseDocPath("$.actor.login"))
	return []lab8Arm{
		{"document", `{"fields":[{"name":"k","type":"int64"},{"name":"d","type":"document"}],"key":["k"]}`, func(k int, b []byte) json.RawMessage {
			return fmt.Appendf(nil, `{"op":"put","row":{"k":%d,"d":%s}}`, k, b)
		}, func(r *TypedRow) string {
			v, _, _ := DocIn(r.Values[0].B).Find(path)
			return string(must2(v.Bytes())[1:])
		}, []string{"d"}},
		{"text", `{"fields":[{"name":"k","type":"int64"},{"name":"d","type":"text"}],"key":["k"]}`, func(k int, b []byte) json.RawMessage {
			return fmt.Appendf(nil, `{"op":"put","row":{"k":%d,"d":%s}}`, k, must2(json.Marshal(string(b))))
		}, func(r *TypedRow) string { return std(r.Values[0].B) }, []string{"d"}},
		{"row", `{"fields":[{"name":"k","type":"int64"},{"name":"login","type":"text"},{"name":"type","type":"text"},{"name":"at","type":"text"},{"name":"d","type":"text"}],"key":["k"]}`, func(k int, b []byte) json.RawMessage {
			v := struct {
				Type  string
				At    string `json:"created_at"`
				Actor struct{ Login string }
			}{}
			must2(0, json.Unmarshal(b, &v))
			return fmt.Appendf(nil, `{"op":"put","row":{"k":%d,"login":%q,"type":%q,"at":%q,"d":%s}}`, k, v.Actor.Login, v.Type, v.At, must2(json.Marshal(string(b))))
		}, func(r *TypedRow) string { return string(r.Values[0].B) }, []string{"login"}},
	}
}

func lab8Lines(t *testing.T, name string) (l [][]byte, n int64) {
	f := must2(os.Open(filepath.Join(os.Getenv("DOC_LAB"), name)))
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		l = append(l, bytes.Clone(sc.Bytes()))
		n += int64(len(sc.Bytes()))
	}
	return l, n
}

func TestDF268Lab(t *testing.T) {
	if os.Getenv("DOC_LAB") == "" {
		t.Skip()
	}
	for _, name := range strings.Split(cmp.Or(os.Getenv("DOC_FILES"), "gh.jsonl,gh2.jsonl"), ",") {
		docs, size := lab8Lines(t, name)
		t.Logf("%s: %d documents, %.1f MB of text", name, len(docs), float64(size)/1e6)
		for round := range 2 {
			arms := lab8Arms()
			arms = append(arms, arms[0]) // A/A
			arms[3].name = "document (again)"
			if round == 1 {
				slices.Reverse(arms)
			}
			for _, a := range arms {
				dir := t.TempDir()
				s := must2(OpenStore(dir))
				id := must2(s.TypedCreate(must2(df268LabSchema(a.schema)), "")).ID
				wall, cpu, peak := lab8Peak(func() {
					for at := 0; at < len(docs); at += 2000 {
						var ops []json.RawMessage
						for i := at; i < min(at+2000, len(docs)); i++ {
							ops = append(ops, a.row(i, docs[i]))
						}
						must2(s.TypedCommit(id, &TypedBatch{Raw: ops}))
					}
				})
				loaded := lab8Disk(dir)
				rd := must2(s.TypedOpen(id, 0))
				r := rand.New(rand.NewPCG(1, 2))
				var point, path []time.Duration
				for range 3000 {
					k := []TypedValue{TypedInt(int64(r.IntN(len(docs))))}
					t0 := time.Now()
					row, _, err := rd.Get(k, nil, false)
					mustOK(t, err)
					_ = row
					point = append(point, time.Since(t0))
					k = []TypedValue{TypedInt(int64(r.IntN(len(docs))))}
					t0 = time.Now()
					row, _, err = rd.Get(k, a.fields, false)
					mustOK(t, err)
					if a.login(row) == "" {
						t.Fatal("no login")
					}
					path = append(path, time.Since(t0))
				}
				sum := 0
				scan, scanCPU, scanPeak := lab8Peak(func() {
					for q := (TypedScan{Fields: a.fields}); ; {
						st, err := rd.Scan(q, func(r *TypedRow) error { sum += len(a.login(r)); return nil })
						mustOK(t, err)
						if q.After = st.Next; q.After == "" {
							break
						}
					}
				})
				rd.Close()
				for g := range 100 { // a generation changes one member deep in 5 documents
					var ops []json.RawMessage
					for range 5 {
						i := r.IntN(len(docs))
						ops = append(ops, a.row(i, bytes.Replace(docs[i], []byte(`"public":true`), fmt.Appendf(nil, `"public":true,"seen":%d`, g), 1)))
					}
					must2(s.TypedCommit(id, &TypedBatch{Raw: ops}))
				}
				mustOK(t, s.Close())
				t.Logf("  %-17s load %5.2fs cpu %5.2fs peak %4.0f MB | %6.2f MB | 100 generations +%5.2f MB | whole %s | login %s | login of all %4.0f ms cpu %4.0f peak %3.0f MB (%d)", a.name, wall.Seconds(), cpu.Seconds(), float64(peak)/1e6, float64(loaded)/1e6, float64(lab8Disk(dir)-loaded)/1e6,
					lab8Q(point), lab8Q(path), scan.Seconds()*1e3, scanCPU.Seconds()*1e3, float64(scanPeak)/1e6, sum)
			}
		}
	}
}

func df268LabSchema(s string) (*TypedSchema, error) {
	x := &TypedSchema{}
	return x, x.UnmarshalJSON([]byte(s))
}

// What a few paths of all documents take as columns with repetition and definition levels (Dremel), beside the documents.
func TestDF268LabColumns(t *testing.T) {
	if os.Getenv("DOC_LAB") == "" {
		t.Skip()
	}
	docs, _ := lab8Lines(t, "gh.jsonl")
	squeeze := func(b []byte) int {
		var z bytes.Buffer
		w := must2(flate.NewWriter(&z, 6))
		w.Write(b)
		w.Close()
		return z.Len()
	}
	var forms [][]byte
	alone, together := 0, 0
	var room []byte
	for _, d := range docs {
		b := must2(DocumentOf(d, DocRefuse))
		forms = append(forms, b)
		alone += squeeze(b)
		if room = append(room, b...); len(room) > 64<<10 {
			together += squeeze(room)
			room = room[:0]
		}
	}
	t.Logf("all documents, deflated: each alone %.2f MB, by 64 KiB %.2f MB", float64(alone)/1e6, float64(together+squeeze(room))/1e6)
	for _, text := range []string{"$.actor.login", "$.type", "$.payload.commits[*].message", "$.payload.commits[*].author.email", "$.payload.pull_request.base.repo.full_name", "$.payload.size"} {
		p := must2(ParseDocPath(text))
		t0 := time.Now()
		n, size := 0, 0
		var levels, vals []byte
		for _, b := range forms {
			last := []int(nil)
			had := false
			mustOK(t, DocIn(b).Select(p, func(at []int, v Doc) error {
				rep := 0
				for had && rep < len(at) && at[rep] == last[rep] {
					rep++
				}
				last, had = slices.Clone(at), true
				levels = append(levels, byte(rep<<4|1))
				s := must2(v.Bytes())
				vals = append(binary.AppendUvarint(vals, uint64(len(s))), s...)
				n++
				return nil
			}))
			if !had {
				levels = append(levels, 0)
			}
			if len(vals) > 64<<10 {
				size += squeeze(vals) + squeeze(levels)
				vals, levels = vals[:0], levels[:0]
			}
		}
		size += squeeze(vals) + squeeze(levels)
		t.Logf("  %-45s %6d values, column of %7d bytes, made in %v", text, n, size, time.Since(t0).Round(time.Millisecond))
	}
}

// Documents of megabytes: one path, and a change, against the text read whole.
func TestDF268LabLarge(t *testing.T) {
	if os.Getenv("DOC_LAB") == "" {
		t.Skip()
	}
	for _, name := range []string{"react", "webpack", "typescript"} {
		text := must2(os.ReadFile(filepath.Join(os.Getenv("DOC_LAB"), "npm-"+name+".json")))
		dir := t.TempDir()
		s := must2(OpenStore(dir))
		d := must2(s.typedCreateAs(newUUIDv7(), DocumentSchema(), "")).ID
		x := must2(s.TypedCreate(must2(df268LabSchema(`{"fields":[{"name":"k","type":"text"},{"name":"d","type":"text"}],"key":["k"]}`)), "")).ID
		put := func(text []byte) (*DocumentResult, *TypedBatchResult) {
			return must2(s.DocumentsCommit(d, &DocumentBatch{Ops: []DocumentOp{{Op: "put", ID: json.RawMessage(`"p"`), Doc: text}}})),
				must2(s.TypedCommit(x, &TypedBatch{Ops: []TypedOp{{Op: "put", Key: []TypedValue{TypedBytes("p")}, Set: []TypedCell{{2, TypedBytes(text)}}}}}))
		}
		a, b := put(text)
		v := struct {
			Versions map[string]json.RawMessage
			Tags     map[string]string `json:"dist-tags"`
		}{}
		mustOK(t, json.Unmarshal(text, &v))
		latest := v.Tags["latest"]
		want := struct{ Dist struct{ Shasum string } }{}
		mustOK(t, json.Unmarshal(v.Versions[latest], &want))
		path := must2(ParseDocPath("$.versions" + string(docAppendStep(nil, latest)) + ".dist.shasum"))
		key := []TypedValue{TypedBytes("p")}
		var l [3][]time.Duration
		var peak [2]int64
		chunks, read := int64(0), int64(0)
		for i := range 60 {
			one := func() {
				rd := must2(s.DocumentsOpen(d, 0, ""))
				e := must2(rd.Document(key))
				v, ok, err := e.Find(path)
				if err != nil || !ok || string(must2(v.Bytes())[1:]) != want.Dist.Shasum {
					t.Fatal(ok, err)
				}
				chunks, read = e.Read()
				rd.Close()
			}
			all := func(parse bool) {
				rd := must2(s.TypedOpen(x, 0))
				r, _, err := rd.Get(key, []string{"d"}, false)
				mustOK(t, err)
				if parse {
					v := struct {
						Versions map[string]struct{ Dist struct{ Shasum string } }
					}{}
					mustOK(t, json.Unmarshal(r.Values[0].B, &v))
				}
				rd.Close()
			}
			if i == 0 {
				for k, fn := range []func(){one, func() { all(true) }} {
					var m [2]runtime.MemStats
					runtime.ReadMemStats(&m[0])
					fn()
					runtime.ReadMemStats(&m[1])
					peak[k] = int64(m[1].TotalAlloc - m[0].TotalAlloc)
				}
			}
			t0 := time.Now()
			one()
			l[0] = append(l[0], time.Since(t0))
			if i%3 == 0 {
				t0 = time.Now()
				all(true)
				l[1] = append(l[1], time.Since(t0))
				t0 = time.Now()
				all(false)
				l[2] = append(l[2], time.Since(t0))
			}
		}
		t.Logf("%-10s %.1f MB: document %.1f MB in %d chunks (%.2f MB stored), text %d chunks (%.2f)", name, float64(len(text))/1e6, float64(must2(s.RecordsRootAt(d, 0)).ValueBytes)/1e6, a.ChunksNew, float64(a.ChunkBytes)/1e6, b.ChunksNew, float64(b.ChunkBytes)/1e6)
		t.Logf("  a path: %s, %d chunks, %.0f KB, allocates %.1f MB | text read and parsed: %s, allocates %.1f MB | text read: %s", lab8Q(l[0]), chunks, float64(read)/1e3, float64(peak[0])/1e6, lab8Q(l[1]), float64(peak[1])/1e6, lab8Q(l[2]))
		// A version more, as a publication adds it: at the end of the text's object, in the middle of the names' order.
		more := bytes.Replace(text, fmt.Appendf(nil, `"versions":{`), fmt.Appendf(nil, `"versions":{"%s-lab":%s,`, latest, v.Versions[latest]), 1)
		if len(more) == len(text) {
			t.Fatal("no versions")
		}
		a, b = put(more)
		t.Logf("  a version more: document %d chunks (%.0f KB), text %d (%.0f KB)", a.ChunksNew, float64(a.ChunkBytes)/1e3, b.ChunksNew, float64(b.ChunkBytes)/1e3)
		mustOK(t, s.Close())
	}
}

// The alternative to one value in chunks: a tree of records, one per container of more than 1 KiB, in which larger parts are names (32 bytes) of records of their own.
// Priced from the documents alone: what a change writes, what a path reads, and how many records there are.
func TestDF268LabSegments(t *testing.T) {
	if os.Getenv("DOC_LAB") == "" {
		t.Skip()
	}
	type seg struct{ n, size int }
	var cut func(d Doc, all map[[32]byte]int) (int, [32]byte)
	cut = func(d Doc, all map[[32]byte]int) (int, [32]byte) { // size of its record, and its name
		if d.n <= 1<<10 {
			return int(d.n), sha256.Sum256(must2(d.Bytes()))
		}
		h := sha256.New()
		var k DocKind
		k, _ = d.Kind()
		if k != DocArray && k != DocObject {
			b := must2(d.Bytes())
			all[sha256.Sum256(b)] = len(b)
			return 32, sha256.Sum256(b)
		}
		size, n := 0, 0
		end := func() { // records of at most about 4 KiB, as nodes of maps are
			all[[32]byte(h.Sum(nil))] = size
			size = 0
		}
		top := sha256.New()
		mustOK(t, d.Each(0, func(i int, name []byte, v Doc) error {
			m, sum := cut(v, all)
			if v.n > 1<<10 {
				m = 32
			}
			h.Write(name)
			h.Write(sum[:])
			n++
			if size += len(name) + m + 3; size > 2<<10 && sum[0]&1 == 0 || size > 8<<10 {
				end()
				top.Write(h.Sum(nil))
				h.Reset()
			}
			return nil
		}))
		end()
		top.Write(h.Sum(nil))
		return 32, [32]byte(top.Sum(nil))
	}
	for _, name := range []string{"react", "webpack", "typescript"} {
		text := must2(os.ReadFile(filepath.Join(os.Getenv("DOC_LAB"), "npm-"+name+".json")))
		v := struct{ Versions map[string]json.RawMessage }{}
		mustOK(t, json.Unmarshal(text, &v))
		var last string
		for k := range v.Versions {
			last = max(last, k)
		}
		more := bytes.Replace(text, []byte(`"versions":{`), fmt.Appendf(nil, `"versions":{"%s-lab":%s,`, last, v.Versions[last]), 1)
		a, b := map[[32]byte]int{}, map[[32]byte]int{}
		cut(DocIn(must2(DocumentOf(text, DocRefuse))), a)
		cut(DocIn(must2(DocumentOf(more, DocRefuse))), b)
		var all, new seg
		for k, n := range b {
			all.n, all.size = all.n+1, all.size+n
			if _, ok := a[k]; !ok {
				new.n, new.size = new.n+1, new.size+n
			}
		}
		t.Logf("%-10s %6d records, %.1f MB (and %.1f MB of keys and digests); a version more writes %d of them, %.0f KB", name, all.n, float64(all.size)/1e6, float64(all.n*72)/1e6, new.n, float64(new.size)/1e3)
	}
}
