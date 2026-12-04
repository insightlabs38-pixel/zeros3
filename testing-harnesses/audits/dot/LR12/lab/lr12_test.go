package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func lr12Roster(t *testing.T, name string, hold func(lr12Row, []byte)) []lr12Row {
	t.Helper()
	f, e := os.Open(filepath.Join("input", name+".tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	ar := tar.NewReader(z)
	roster := make([]lr12Row, 0, 1200)
	seen := make(map[lr12Row]bool, 1200)
	left := int64(24 << 20)
	for len(roster) < cap(roster) && left > 0 {
		h, e := ar.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA || h.Size <= 0 || h.Size > 512<<10 {
			continue
		}
		if h.Size > left {
			break
		}
		left -= h.Size
		c := newCDCChunker(io.LimitReader(ar, h.Size))
		for len(roster) < cap(roster) {
			p, e := c.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				c.release()
				t.Fatal(e)
			}
			row := lr12Row{sha256.Sum256(p), uint32(len(p))}
			if seen[row] {
				continue
			}
			seen[row] = true
			roster = append(roster, row)
			if hold != nil {
				hold(row, p)
			}
		}
		c.release()
	}
	if len(roster) < 256 {
		t.Fatal("too few native roster rows", name, len(roster))
	}
	return roster
}

type lr12Env struct {
	basis  *lr12Index
	target []lr12Row
	store  *Store
	client syncClientConfig
}

func lr12Setup(t *testing.T, a, b string) *lr12Env {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	old := lr12Roster(t, a, func(row lr12Row, data []byte) {
		sum, e := s.casWrite(data)
		if e != nil || sum != row.sum {
			t.Fatalf("actual native CAS materialization: %v", e)
		}
	})
	basis := lr12MakeIndex(old)
	dst := lr12Roster(t, b, nil)
	creds := Credentials{AccessKeyID: "lr12local", SecretAccessKey: "local-fixture-not-a-real-credential"}
	srv := NewServer(s, creds, "us-east-1")
	srv.lr12Basis = basis
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return &lr12Env{basis, dst, s, syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: "us-east-1", HTTPClient: ts.Client()}}
}
func (e *lr12Env) post(t *testing.T, body []byte, code int) ([]byte, time.Duration) {
	t.Helper()
	start := time.Now()
	r, res, err := e.client.signAndDo(context.Background(), http.MethodPost, nativeBatchNegotiate, body, nil)
	elapsed := time.Since(start)
	if err != nil || r.StatusCode != code {
		t.Fatalf("expected %d, local response %v: %s: %v", code, r, res, err)
	}
	return res, elapsed
}
func lr12EncodeOK(t *testing.T, m int, rows []lr12Row, b *lr12Index) []byte {
	t.Helper()
	data, err := lr12Encode(m, rows, b)
	if err != nil {
		t.Fatal(m, err)
	}
	parsed, err := lr12Decode(data, b)
	if err != nil || !slices.Equal(rows, parsed) {
		t.Fatal("exact ordered representation differs", m, len(rows), err)
	}
	return data
}
func lr12Expected(t *testing.T, e *lr12Env, rows []lr12Row) int {
	t.Helper()
	no := 0
	for _, row := range rows {
		isBase := e.basis.pos[row] != 0
		n, err := e.store.casStatOrVirtual(row.sum)
		present := err == nil && n == int64(row.n)
		if isBase != present {
			t.Fatal("physical store/base roster differ")
		}
		if present {
			no++
		}
	}
	return no
}
func lr12ReadReply(t *testing.T, e *lr12Env, rows []lr12Row, body []byte) {
	t.Helper()
	var r nativeBatchMissing
	if err := json.Unmarshal(body, &r); err != nil || r.Count != len(rows) || r.Version != nativeBatchVersion || len(r.Bits) != (len(rows)+7)/8 {
		t.Fatalf("native bitset framing %d %v", len(rows), err)
	}
	for i, row := range rows {
		present := e.basis.pos[row] != 0
		missing := r.Bits[i/8]&(1<<uint(i%8)) != 0
		if present == missing {
			t.Fatal("native ordered membership differs from actual base", i)
		}
	}
}

func lr12Replay(t *testing.T, family string, e *lr12Env, width int) {
	var req, res, enc, dec, rtt [5]int64
	var no, batches int
	for off := 0; off < len(e.target); off += width {
		rows := e.target[off:min(off+width, len(e.target))]
		no += lr12Expected(t, e, rows)
		var baseline []byte
		for mode := range 5 {
			now := time.Now()
			b, err := lr12Encode(mode, rows, e.basis)
			if err != nil {
				t.Fatal(err)
			}
			enc[mode] += time.Since(now).Nanoseconds()
			now = time.Now()
			round, err := lr12Decode(b, e.basis)
			dec[mode] += time.Since(now).Nanoseconds()
			if err != nil || !slices.Equal(round, rows) {
				t.Fatal("ordered rows", family, mode, off, err)
			}
			got, elapsed := e.post(t, b, 200)
			if mode == 0 {
				lr12ReadReply(t, e, rows, got)
				baseline = got
			}
			if !bytes.Equal(got, baseline) {
				t.Fatal("native vote differs", family, mode, off)
			}
			req[mode] += int64(len(b))
			res[mode] += int64(len(got))
			rtt[mode] += elapsed.Nanoseconds()
		}
		batches++
	}
	var cold int
	for off := 0; off < len(e.basis.rows); off += width {
		cold += len(lr12EncodeOK(t, lr12Raw, e.basis.rows[off:min(off+width, len(e.basis.rows))], nil))
	}
	for m := range req {
		fmt.Printf("WIRE,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n", family, width, m, len(e.target), no, batches, req[m], res[m], cold, enc[m], dec[m], rtt[m])
	}
}
func lr12Timing(t *testing.T, family string, e *lr12Env, width, reps int) {
	rows := e.target[:min(width, len(e.target))]
	var reusable [5][]byte
	for m := range reusable {
		reusable[m] = lr12EncodeOK(t, m, rows, e.basis)
	}
	std, _ := e.post(t, reusable[0], 200)
	for i := 0; i < reps; i++ {
		for j := 0; j < 5; j++ {
			m := (j + i) % 5
			start := time.Now()
			enc, err := lr12Encode(m, rows, e.basis)
			cost := time.Since(start)
			if err != nil || !bytes.Equal(enc, reusable[m]) {
				t.Fatal("nondeterministic sender encode", i, m, err)
			}
			now := time.Now()
			decoded, err := lr12Decode(enc, e.basis)
			dt := time.Since(now)
			if err != nil || !slices.Equal(decoded, rows) {
				t.Fatal("nondeterministic receiver parse", i, m, err)
			}
			data, rt := e.post(t, reusable[m], 200)
			if !bytes.Equal(data, std) {
				t.Fatal("timed bitset")
			}
			fmt.Printf("TIME,%s,%d,%d,%d,%d,%d,%d,%d,%d\n", family, width, i, m, len(rows), len(enc), cost.Nanoseconds(), dt.Nanoseconds(), rt.Nanoseconds())
		}
	}
}
func lr12Controls(t *testing.T, family string, e *lr12Env) {
	rows := e.target[:min(1024, len(e.target))]
	collisionFree := make([]lr12Row, len(e.basis.rows))
	for i := range collisionFree {
		collisionFree[i] = lr12Row{sha256.Sum256([]byte(fmt.Sprintf("unrelated seeded control %08d", i))), uint32(i%65535 + 1)}
	}
	wrong := lr12MakeIndex(collisionFree)
	distinct := lr12EncodeOK(t, lr12Basis, rows, wrong)
	data, delay := e.post(t, distinct, 409)
	raw := lr12EncodeOK(t, lr12Raw, rows, nil)
	exact, rt := e.post(t, raw, 200)
	lr12ReadReply(t, e, rows, exact)
	goodBytes := len(lr12EncodeOK(t, lr12Basis, rows, e.basis))
	fmt.Printf("FALLBACK,%s,%d,%d,%d,%d,%d,%d,%d,%d\n", family, len(rows), goodBytes, len(distinct), len(data), len(raw), len(exact), delay.Nanoseconds(), rt.Nanoseconds())
	mismatch := append([]lr12Row(nil), rows[:12]...)
	mismatch[0].n = mismatch[0].n%uint32(maxSyncChunkBytes) + 1
	dup := append(mismatch, mismatch[3], mismatch[3], mismatch[0])
	var want []byte
	for m := range 5 {
		out, _ := e.post(t, lr12EncodeOK(t, m, dup, e.basis), 200)
		if m == 0 {
			want = out
		}
		if !bytes.Equal(out, want) {
			t.Fatal("duplicate/order or length mismatch case", m)
		}
	}
}
func TestLR12Study(t *testing.T) {
	families := [][3]string{{"go", "go-0", "go-1"}, {"kubernetes", "kube-0", "kube-1"}, {"cpython", "python-0", "python-1"}}
	if os.Getenv("LR12_SCREEN") == "1" {
		families = [][3]string{{"dev", "dev-0", "dev-2"}}
	}
	for _, x := range families {
		t.Run(x[0], func(t *testing.T) {
			e := lr12Setup(t, x[1], x[2])
			fmt.Printf("ROSTER,%s,%d,%d,%x\n", x[0], len(e.basis.rows), len(e.target), e.basis.key)
			for _, w := range []int{64, 256, 1024} {
				lr12Replay(t, x[0], e, w)
				reps := 7
				if w == 1024 {
					reps = 24
				}
				lr12Timing(t, x[0], e, w, reps)
			}
			lr12Controls(t, x[0], e)
		})
	}
}

func TestLR12CodecBoundaries(t *testing.T) {
	rows := []lr12Row{
		{sha256.Sum256([]byte("a")), 1}, {sha256.Sum256([]byte("b")), maxSyncChunkBytes},
	}
	b := lr12MakeIndex(rows)
	bRev := lr12MakeIndex([]lr12Row{rows[1], rows[0]})
	for m := range 5 {
		data := lr12EncodeOK(t, m, rows, b)
		if _, err := lr12Decode(data[:len(data)-1], b); err == nil {
			t.Fatal("truncated packet accepted", m)
		}
		if m == lr12Basis {
			if _, err := lr12Decode(data, bRev); !errors.Is(err, errLR12Basis) {
				t.Fatal("ordered context identity required", err)
			}
		}
	}
}
