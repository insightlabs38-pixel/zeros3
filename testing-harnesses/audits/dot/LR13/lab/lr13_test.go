package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type lr13Probe struct {
	Addr                                            string
	Heap, Live, Alloc, Count, GCs, Pauses, RSS, HWM uint64
}

func lr13Numbers() lr13Probe {
	var x runtime.MemStats
	runtime.ReadMemStats(&x)
	p := lr13Probe{Heap: x.HeapInuse, Live: x.HeapAlloc, Alloc: x.TotalAlloc, Count: x.Mallocs, GCs: uint64(x.NumGC), Pauses: x.PauseTotalNs}
	data, _ := os.ReadFile("/proc/self/status")
	for _, line := range strings.Split(string(data), "\n") {
		a := strings.Fields(line)
		if len(a) >= 2 && (a[0] == "VmRSS:" || a[0] == "VmHWM:") {
			n, _ := strconv.ParseUint(a[1], 10, 64)
			if a[0] == "VmRSS:" {
				p.RSS = n * 1024
			} else {
				p.HWM = n * 1024
			}
		}
	}
	return p
}
func lr13Cred(tag string) Credentials {
	return Credentials{AccessKeyID: "lr13-" + tag, SecretAccessKey: "local-temporary-fixture-" + tag}
}
func lr13Roster(t *testing.T, family string, size, n int, seed *Store) []syncChunkDescriptor {
	t.Helper()
	var r io.Reader
	if family == "dev" {
		r = rand.NewChaCha8([32]byte{8, 31, 13})
	} else {
		f, e := os.Open(filepath.Join("input", family+".tar.gz"))
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		z, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		defer z.Close()
		r = io.LimitReader(z, 12<<20)
	}
	var out []syncChunkDescriptor
	seen := map[[32]byte]bool{}
	block := make([]byte, size)
	for len(out) < n {
		if _, e := io.ReadFull(r, block); e != nil {
			t.Fatal(family, len(out), e)
		}
		sum := sha256.Sum256(block)
		if seen[sum] {
			continue
		}
		seen[sum] = true
		if seed != nil {
			x, e := seed.casWrite(block)
			if e != nil || x != sum {
				t.Fatal("native input", e)
			}
		}
		out = append(out, syncChunkDescriptor{SHA256: hex.EncodeToString(sum[:]), Length: int64(size)})
	}
	return out
}

func lr13Verify(t *testing.T, s *Store, d []syncChunkDescriptor) {
	t.Helper()
	for _, row := range d {
		sum, e := decodeHexSHA256(row.SHA256)
		if e != nil {
			t.Fatal(e)
		}
		p, e := s.casRead(sum)
		if e != nil || int64(len(p)) != row.Length || sha256.Sum256(p) != sum {
			t.Fatal("wrong output", e, len(p), row.Length)
		}
	}
}

type lr13Local struct {
	addr  string
	store *Store
	rows  []syncChunkDescriptor
}

func lr13Server(t *testing.T, tag, family string, size, n int) lr13Local {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	var seed *Store
	if tag == "source" {
		seed = s
	}
	rows := lr13Roster(t, family, size, n, seed)
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	h := &http.Server{Handler: NewServer(s, lr13Cred(tag), "us-east-1")}
	go h.Serve(l)
	t.Cleanup(func() { h.Close() })
	return lr13Local{addr: "http://" + l.Addr().String(), store: s, rows: rows}
}

func TestLR13PeerProcess(t *testing.T) {
	if os.Getenv("LR13_PEER") != "on" {
		t.Skip("only runs as a local native fixture child")
	}
	tag, family := os.Getenv("LR13_SIDE"), os.Getenv("LR13_FAMILY")
	size, e := strconv.Atoi(os.Getenv("LR13_SIZE"))
	if e != nil {
		t.Fatal(e)
	}
	n, e := strconv.Atoi(os.Getenv("LR13_N"))
	if e != nil {
		t.Fatal(e)
	}
	s := lr13Server(t, tag, family, size, n)
	w := json.NewEncoder(os.Stdout)
	if e := w.Encode(lr13Probe{Addr: s.addr}); e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		switch sc.Text() {
		case "gc":
			runtime.GC()
		case "verify":
			lr13Verify(t, s.store, s.rows)
		case "sample":
		case "quit":
			return
		default:
			t.Fatal("unrecognized local fixture signal")
		}
		if e := w.Encode(lr13Numbers()); e != nil {
			t.Fatal(e)
		}
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
}

type lr13Proc struct {
	cmd   *exec.Cmd
	input io.WriteCloser
	out   *json.Decoder
	addr  string
}

func lr13Start(t *testing.T, tag, family string, size, n int) *lr13Proc {
	t.Helper()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestLR13PeerProcess$", "-test.timeout=40s")
	cmd.Env = append(os.Environ(), "GOMAXPROCS=1", "GOGC=100", "GOMEMLIMIT=off", "LR13_PEER=on",
		"LR13_SIDE="+tag, "LR13_FAMILY="+family, "LR13_SIZE="+strconv.Itoa(size), "LR13_N="+strconv.Itoa(n))
	in, e := cmd.StdinPipe()
	if e != nil {
		cancel()
		t.Fatal(e)
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		cancel()
		t.Fatal(e)
	}
	cmd.Stderr = os.Stderr
	if e := cmd.Start(); e != nil {
		cancel()
		t.Fatal(e)
	}
	h := &lr13Proc{cmd: cmd, input: in, out: json.NewDecoder(out)}
	t.Cleanup(func() {
		defer cancel()
		_, _ = io.WriteString(h.input, "quit\n")
		_ = h.input.Close()
		if err := h.cmd.Wait(); err != nil {
			t.Error("fixture peer exit", err)
		}
	})
	var reply lr13Probe
	if e := h.out.Decode(&reply); e != nil || !strings.HasPrefix(reply.Addr, "http://127.0.0.1:") {
		t.Fatal("failed to start local peer", reply, e)
	}
	h.addr = reply.Addr
	return h
}
func (p *lr13Proc) send(t *testing.T, cmd string) lr13Probe {
	t.Helper()
	if _, e := io.WriteString(p.input, cmd+"\n"); e != nil {
		t.Fatal(e)
	}
	var x lr13Probe
	if e := p.out.Decode(&x); e != nil {
		t.Fatal(cmd, e)
	}
	return x
}

type lr13Meter struct {
	owner          *http.Transport
	turns, in, out atomic.Int64
}
type lr13Body struct {
	io.ReadCloser
	out *atomic.Int64
}

func (b lr13Body) Read(p []byte) (int, error) {
	n, e := b.ReadCloser.Read(p)
	b.out.Add(int64(n))
	return n, e
}
func (m *lr13Meter) RoundTrip(r *http.Request) (*http.Response, error) {
	m.turns.Add(1)
	m.in.Add(r.ContentLength)
	resp, e := m.owner.RoundTrip(r)
	if e == nil {
		resp.Body = lr13Body{resp.Body, &m.out}
	}
	return resp, e
}
func lr13Diff(tag string, start, end lr13Probe) {
	fmt.Printf("MEM,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n", tag, end.Alloc-start.Alloc, end.Count-start.Count,
		end.GCs-start.GCs, end.Pauses-start.Pauses, start.Heap, end.Heap, start.RSS, end.RSS, start.HWM, end.HWM)
}

func TestLR13Cell(t *testing.T) {
	family, topo, lane := os.Getenv("LR13_FAMILY"), os.Getenv("LR13_TOPO"), os.Getenv("LR13_LANE")
	if family == "" {
		t.Skip("choose the lab cell through run.sh")
	}
	size, n, waves, target := 4096, 64, 36, int64(64<<10)
	if lane == "large" {
		size, n, waves, target = 32768, 32, 18, 128<<10
	}
	var srcAddr, dstAddr string
	var srcProc, dstProc *lr13Proc
	var dstInProc lr13Local
	var rows []syncChunkDescriptor
	if topo == "split" {
		srcProc = lr13Start(t, "source", family, size, n)
		dstProc = lr13Start(t, "dest", family, size, n)
		srcAddr, dstAddr = srcProc.addr, dstProc.addr
		rows = lr13Roster(t, family, size, n, nil)
	} else if topo == "shared" {
		src := lr13Server(t, "source", family, size, n)
		dstInProc = lr13Server(t, "dest", family, size, n)
		srcAddr, dstAddr = src.addr, dstInProc.addr
		rows = src.rows
		if !slices.Equal(rows, dstInProc.rows) {
			t.Fatal("fixture inputs differ")
		}
	} else {
		t.Fatal("unknown topology", topo)
	}
	pol := bulkPolicy{maxRecords: 32, targetBytes: target}
	expected := int64(0)
	dense := int64(0)
	frames := int64(0)
	for _, b := range planBulkBatches(rows, pol) {
		frames++
		dense += bulkFrameSize(bulkKindData, b)
		expected += bulkFrameSize(bulkKindFetch, b)
	}
	makeClient := func(tag, addr string) (syncClientConfig, *lr13Meter) {
		tr := &http.Transport{MaxIdleConnsPerHost: 4}
		t.Cleanup(tr.CloseIdleConnections)
		mt := &lr13Meter{owner: tr}
		return syncClientConfig{Endpoint: addr, Creds: lr13Cred(tag), Region: "us-east-1", HTTPClient: &http.Client{Transport: mt, Timeout: 7 * time.Second}}, mt
	}
	src, sm := makeClient("source", srcAddr)
	dst, dm := makeClient("dest", dstAddr)
	run := func() {
		if e := relayBulkChunks(context.Background(), 4, src, dst, pol, rows, "separated lab"); e != nil {
			t.Fatal(e)
		}
	}
	for range 3 {
		run()
	}
	var s0, d0 lr13Probe
	if topo == "split" {
		s0 = srcProc.send(t, "gc")
		d0 = dstProc.send(t, "gc")
	}
	runtime.GC()
	start := lr13Numbers()
	q0, qb0, qr0 := sm.turns.Load(), sm.in.Load(), sm.out.Load()
	dt0, db0, dr0 := dm.turns.Load(), dm.in.Load(), dm.out.Load()
	times := make([]int64, waves)
	for i := range times {
		begin := time.Now()
		run()
		times[i] = time.Since(begin).Nanoseconds()
	}
	end := lr13Numbers()
	srcN, srcBody, srcReply := sm.turns.Load()-q0, sm.in.Load()-qb0, sm.out.Load()-qr0
	dstN, dstBody, dstReply := dm.turns.Load()-dt0, dm.in.Load()-db0, dm.out.Load()-dr0
	if srcN != frames*int64(waves) || srcN != dstN || srcBody != expected*int64(waves) || srcReply != dense*int64(waves) || dstBody != srcReply {
		t.Fatal("different actual signed wire work", srcN, dstN, srcBody, srcReply, dstBody)
	}
	var idle int64
	bulkFrames.Lock()
	for _, f := range bulkFrames.free {
		idle += int64(cap(f))
	}
	bulkFrames.Unlock()
	if topo == "split" {
		s1, d1 := srcProc.send(t, "sample"), dstProc.send(t, "sample")
		lr13Diff("source", s0, s1)
		lr13Diff("dest", d0, d1)
		dstProc.send(t, "verify")
	} else {
		lr13Verify(t, dstInProc.store, rows)
	}
	lr13Diff("client", start, end)
	slices.Sort(times)
	fmt.Printf("CELL,%s,%s,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n", family, topo, lane, size, n, waves, srcN, dstN, srcBody, srcReply, dstReply, idle, times[len(times)/2-1])
	fmt.Printf("P95,%d\n", times[(95*len(times)+99)/100-1])
}
