package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

type gocache1126Run func(gocacheConfig, io.Reader, io.Writer) (GocacheStats, error)

func gocache1126Start(t *testing.T, cfg gocacheConfig, run gocache1126Run) *df175Go {
	t.Helper()
	ir, iw := io.Pipe()
	or, ow := io.Pipe()
	g := &df175Go{t: t, in: iw, wait: map[int64]chan gocacheResponse{0: make(chan gocacheResponse, 1)}, stats: make(chan GocacheStats, 1)}
	cfg.Job = "local-backlog"
	cfg.Dir = t.TempDir()
	cfg.Log = io.Discard
	hello := g.wait[0]
	go func() {
		st, e := run(cfg, ir, ow)
		if e != nil {
			t.Errorf("healthy protocol: %v", e)
		}
		ow.Close()
		g.stats <- st
	}()
	go func() {
		d := json.NewDecoder(or)
		for {
			var r gocacheResponse
			if d.Decode(&r) != nil {
				return
			}
			g.mu.Lock()
			ch := g.wait[r.ID]
			delete(g.wait, r.ID)
			g.mu.Unlock()
			if ch == nil {
				t.Errorf("unmatched reply")
				return
			}
			ch <- r
		}
	}()
	if r := <-hello; strings.Join(r.KnownCommands, ",") != "get,put,close" {
		t.Fatal(r)
	}
	return g
}
func TestBacklogGoCache1128Archives(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1126_ROOT")
	fs, e := filepath.Glob(filepath.Join(root, "cacheidle1023-study", "corpus", "*.a"))
	if e != nil || len(fs) != 32 {
		t.Fatal("pinned corpus")
	}
	type rec struct {
		name string
		b    []byte
		sum  [32]byte
	}
	var rows []rec
	for _, p := range fs {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(b)
		if !strings.HasSuffix(filepath.Base(p), fmt.Sprintf("-%x.a", h)) {
			t.Fatal("source identity")
		}
		rows = append(rows, rec{filepath.Base(p), b, h})
	}
	small, e := filepath.Glob(filepath.Join(root, "multicache1050-study", "corpus", "*"))
	if e != nil || len(small) == 0 {
		t.Fatal("second real compiler corpus")
	}
	for _, p := range small {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(b)
		if filepath.Base(p) != fmt.Sprintf("%x", h) {
			t.Fatal("small corpus identity")
		}
		rows = append(rows, rec{"small-" + filepath.Base(p), b, h})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].name < rows[j].name })
	for trial := 0; trial < 4; trial++ {
		for j := 0; j < 2; j++ {
			mode := (trial + j) % 2
			t.Run(fmt.Sprintf("trial%d-mode%d", trial, mode), func(t *testing.T) {
				run := runGocacheProtocolStock1126
				if mode == 1 {
					run = runGocacheProtocol
				}
				// Separate exact empty native tree each arm, same signed loopback configuration; no external host.
				s := df163Open(t, t.TempDir())
				peer := df145Serve(t, s)
				tree := df175Cache(t, peer)
				cfg := gocacheConfig{Peer: peer, Tree: tree}
				g := gocache1126Start(t, cfg, run)
				expected := map[string][]byte{"empty": {}, "one": {7}}
				for _, p := range rows {
					expected[p.name] = p.b
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				g.put("empty", []byte{})
				g.put("one", []byte{7})
				for _, p := range rows {
					g.put(p.name, p.b)
				}
				st := g.close()
				runtime.ReadMemStats(&b)
				wall := time.Since(at)
				if st.Puts != int64(len(rows)+2) || st.Status != "committed" || st.Published == 0 {
					t.Fatal("commit result", st)
				}
				df175Disk(t, s, tree, st.Published, expected)
				rd := gocache1126Start(t, gocacheConfig{Peer: peer, Tree: tree, Gen: st.Published}, run)
				rd.get("empty", []byte{})
				rd.get("one", []byte{7})
				for _, p := range rows {
					rd.get(p.name, p.b)
				}
				last := rd.close()
				if last.Hits != int64(len(rows)+2) || last.Status != "read-only" {
					t.Fatal("independent exact pinned warm read", last)
				}
				t.Logf("gocache1128_archive trial=%d mode=%d puts=%d published=%d sent=%d wire=%d heldout_hits=%d wall_ns=%d alloc=%d", trial, mode, st.Puts, st.Published, st.SentBytes, st.SentWire, last.Hits, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				if e := s.Close(); e != nil {
					t.Fatal(e)
				}
			})
		}
	}
}

func TestBacklogGoCache1128Child(t *testing.T) {
	raw := os.Getenv("ZEROS3_BACKLOG_1126_CHILD")
	if raw == "" {
		return
	}
	var cfg struct {
		Endpoint, Key, Secret, Region, Tree, Dir string
		Mode                                     int
		ReadOnly                                 bool
	}
	if e := json.Unmarshal([]byte(raw), &cfg); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(2)
	}
	c := gocacheConfig{Peer: syncClientConfig{Endpoint: cfg.Endpoint, Bucket: "b", Key: "k", Creds: Credentials{AccessKeyID: cfg.Key, SecretAccessKey: cfg.Secret}, Region: cfg.Region}, Tree: cfg.Tree, Dir: cfg.Dir, Job: "real-go-build", ReadOnly: cfg.ReadOnly, Log: os.Stderr}
	run := runGocacheProtocolStock1126
	if cfg.Mode == 1 {
		run = runGocacheProtocol
	}
	st, e := run(c, os.Stdin, os.Stdout)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if p := os.Getenv("ZEROS3_BACKLOG_1126_RECEIPT"); p != "" {
		b, _ := json.Marshal(st)
		if e := os.WriteFile(p, b, 0600); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
	}
	os.Exit(0)
}
func TestBacklogGoCache1128ActualGo(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if e = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/healthycache\n\ngo 1.27\n"), 0600); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 8; i++ {
		p := filepath.Join(dir, fmt.Sprintf("p%d", i))
		if e = os.Mkdir(p, 0700); e != nil {
			t.Fatal(e)
		}
		var b bytes.Buffer
		fmt.Fprintf(&b, "package p%d\nvar Values = [...]uint64{\n", i)
		for j := 0; j < 18000; j++ {
			fmt.Fprintf(&b, "%d,", uint64(i+1)*uint64(j+1)*0x9e3779b9)
		}
		b.WriteString("}\n")
		if e = os.WriteFile(filepath.Join(p, "values.go"), b.Bytes(), 0600); e != nil {
			t.Fatal(e)
		}
	}
	for trial := 0; trial < 3; trial++ {
		for j := 0; j < 2; j++ {
			mode := (trial + j) % 2
			t.Run(fmt.Sprintf("trial%d-mode%d", trial, mode), func(t *testing.T) {
				s := df163Open(t, t.TempDir())
				peer := df145Serve(t, s)
				tree := df175Cache(t, peer)
				for phase := 0; phase < 2; phase++ {
					local := t.TempDir()
					receipt := filepath.Join(t.TempDir(), "receipt.json")
					cfg := struct {
						Endpoint, Key, Secret, Region, Tree, Dir string
						Mode                                     int
						ReadOnly                                 bool
					}{peer.Endpoint, peer.Creds.AccessKeyID, peer.Creds.SecretAccessKey, peer.Region, tree, local, mode, phase == 1}
					cjson, _ := json.Marshal(cfg)
					cmd := exec.Command("go", "build", "./...")
					cmd.Dir = dir
					// Replace environment keys explicitly, never reuse remote credentials.
					env := []string{}
					for _, v := range os.Environ() {
						k, _, _ := strings.Cut(v, "=")
						switch k {
						case "GOCACHE", "GOCACHEPROG", "ZEROS3_BACKLOG_1126_CHILD", "ZEROS3_BACKLOG_1126_RECEIPT", "GOFLAGS":
							continue
						}
						env = append(env, v)
					}
					cmd.Env = append(env, "GOCACHE="+local, "GOCACHEPROG="+exe+" -test.run=^TestBacklogGoCache1128Child$", "ZEROS3_BACKLOG_1126_CHILD="+string(cjson), "ZEROS3_BACKLOG_1126_RECEIPT="+receipt, "GOFLAGS=")
					var log bytes.Buffer
					cmd.Stdout = &log
					cmd.Stderr = &log
					at := time.Now()
					if e = cmd.Run(); e != nil {
						t.Fatalf("actual Go build mode%d phase%d: %v %s", mode, phase, e, log.String())
					}
					var st GocacheStats
					b, e := os.ReadFile(receipt)
					if e != nil {
						t.Fatal("actual build receipt", e, log.String())
					}
					if e = json.Unmarshal(b, &st); e != nil {
						t.Fatal(e)
					}
					if phase == 0 && (st.Puts < 8 || st.Status != "committed" || st.Published == 0) {
						t.Fatal("actual cold build", st)
					}
					if phase == 1 && (st.Hits < 8 || st.Status != "read-only") {
						t.Fatal("actual warm remote generation", st)
					}
					t.Logf("gocache1128_actual_go trial=%d mode=%d phase=%d puts=%d gets=%d hits=%d status=%s published=%d fetched=%d sent=%d wall_ns=%d", trial, mode, phase, st.Puts, st.Gets, st.Hits, st.Status, st.Published, st.FetchedBytes, st.SentBytes, time.Since(at).Nanoseconds())
					r, e := s.FileTreeOpenReader(tree, 0)
					if e != nil {
						t.Fatal(e)
					}
					if e = r.Check(); e != nil {
						t.Fatal(e)
					}
					r.Close()
				}
				if e := s.Close(); e != nil {
					t.Fatal(e)
				}
			})
		}
	}
}
