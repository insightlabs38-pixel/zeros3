//go:build df228lab

package main

// DF228 lab: a register of committed generations on separate server processes of this host, with members killed and
// started again; against one server's conditional PUT, the single home of a pool (section 16zk). Results are printed as
// JSON lines. DF228_BIN is a build of the candidate.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type df228Proc struct {
	dir, addr string
	cmd       *exec.Cmd
}

func df228Start(t *testing.T, bin string, p *df228Proc) {
	t.Helper()
	if p.addr == "" {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		mustOK(t, err)
		p.addr = l.Addr().String()
		l.Close()
	}
	p.cmd = exec.Command(bin, "serve", "-store", p.dir, "-addr", p.addr)
	p.cmd.Stdout, p.cmd.Stderr = nil, nil
	mustOK(t, p.cmd.Start())
	for i := 0; ; i++ {
		if c, err := net.Dial("tcp", p.addr); err == nil {
			c.Close()
			return
		}
		if i == 500 {
			t.Fatalf("%s does not start", p.addr)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (p *df228Proc) kill() { p.cmd.Process.Signal(syscall.SIGKILL); p.cmd.Wait() }

func df228Pct(d []time.Duration, q float64) float64 {
	s := slices.Clone(d)
	slices.Sort(s)
	if len(s) == 0 {
		return 0
	}
	return float64(s[min(len(s)-1, int(q*float64(len(s))))].Microseconds()) / 1000
}

func df228Emit(v map[string]any) {
	b, _ := json.Marshal(v)
	fmt.Println(string(b))
}

func TestDF228Lab(t *testing.T) {
	bin := os.Getenv("DF228_BIN")
	if bin == "" {
		t.Skip("DF228_BIN")
	}
	n := 3
	if x := os.Getenv("DF228_MEMBERS"); x != "" {
		fmt.Sscan(x, &n)
	}
	base := syncClientConfig{Region: defaultRegion, Creds: Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}}
	procs := make([]*df228Proc, n)
	var args []string
	for i := range procs {
		procs[i] = &df228Proc{dir: t.TempDir()}
		df228Start(t, bin, procs[i])
		defer procs[i].kill()
		args = append(args, fmt.Sprintf("m%d=http://%s", i, procs[i].addr))
	}
	cfg, err := decisionConfigure("lab", args, base, nil)
	mustOK(t, err)
	cl, err := NewDecisionClient(cfg, base, nil)
	mustOK(t, err)
	ctx := context.Background()
	_, err = cl.Init(ctx)
	mustOK(t, err)
	_, err = cl.Take(ctx, "m0", "take-1", nil)
	mustOK(t, err)
	parts := func(k int) []PoolPart {
		out := make([]PoolPart, k)
		for i := range out {
			out[i] = PoolPart{Kind: "tree", ID: newUUIDv7(), Generation: uint64(i + 1), Commitment: strings.Repeat("ab", 32)}
		}
		return out
	}
	measure := func(name string, ops int, fn func(i int) error) []time.Duration {
		var d []time.Duration
		st0 := cl.Stats()
		for i := range ops {
			t0 := time.Now()
			mustOK(t, fn(i))
			d = append(d, time.Since(t0))
		}
		st := cl.Stats()
		df228Emit(map[string]any{"members": n, "case": name, "ops": ops, "p50_ms": df228Pct(d, .5), "p99_ms": df228Pct(d, .99),
			"requests_per_op": float64(st.Requests-st0.Requests) / float64(ops), "answers_per_op": float64(st.Answers-st0.Answers) / float64(ops),
			"sent_per_op": (st.Sent - st0.Sent) / int64(ops), "received_per_op": (st.Received - st0.Received) / int64(ops),
			"one_round_reads": st.Reads1 - st0.Reads1, "conflicts": st.Conflicts - st0.Conflicts})
		return d
	}
	for _, k := range []int{1, 100, 1000} {
		ps := parts(k)
		_, err := cl.Commit(ctx, "m0", 1, ps, fmt.Sprint("fill", k))
		mustOK(t, err)
		measure(fmt.Sprintf("commit, %d roots in the value", k), 100, func(i int) error {
			p := ps[0]
			p.Generation = uint64(i + 2)
			_, err := cl.Commit(ctx, "m0", 1, []PoolPart{p}, fmt.Sprint("k", k, "-", i))
			return err
		})
		measure(fmt.Sprintf("read, %d roots", k), 100, func(i int) error { _, err := cl.Read(ctx); return err })
		var size int64
		filepath.WalkDir(filepath.Join(procs[1].dir, decisionDir), func(p string, d os.DirEntry, err error) error {
			if i, err := os.Stat(p); err == nil && !i.IsDir() {
				size += i.Size()
			}
			return nil
		})
		v, _ := cl.Read(ctx)
		b, _ := json.Marshal(v)
		df228Emit(map[string]any{"members": n, "case": "state file", "roots": len(v.Roots), "value_bytes": len(b), "file_bytes": size})
	}

	// The baseline: the same value once, on one server, by a conditional PUT (what a pool's home does).
	home := base
	home.Endpoint = "http://" + procs[0].addr
	v, _ := cl.Read(ctx)
	value, _ := json.Marshal(v)
	resp, _, err := home.signAndDo(ctx, http.MethodPut, "/home", nil, nil)
	mustOK(t, err)
	etag := ""
	measure("single home: PUT If-Match, 1000 roots", 100, func(i int) error {
		hdr := map[string]string{"Content-Type": "application/json"}
		if etag != "" {
			hdr["If-Match"] = etag
		}
		resp, _, err = home.signAndDo(ctx, http.MethodPut, "/home/register.json", value, hdr)
		if err == nil && resp.StatusCode != 200 {
			err = fmt.Errorf("%s", resp.Status)
		}
		if err == nil {
			etag = resp.Header.Get("ETag")
		}
		return err
	})

	// A member is killed and comes back: decisions go on meanwhile; how long until it holds the newest value again.
	one := parts(1)[0]
	gen := uint64(1)
	bump := func() []PoolPart { gen++; p := one; p.Generation = gen; return []PoolPart{p} }
	_, err = cl.Commit(ctx, "m0", 1, bump(), "shrink")
	mustOK(t, err)
	victim := procs[n-1]
	victim.kill()
	measure("commit, one member killed", 50, func(i int) error { _, err := cl.Commit(ctx, "m0", 1, bump(), fmt.Sprint("down-", i)); return err })
	t0 := time.Now()
	df228Start(t, bin, victim)
	up := time.Since(t0)
	first := time.Now()
	_, err = cl.Commit(ctx, "m0", 1, bump(), "after")
	mustOK(t, err)
	firstMs := float64(time.Since(first).Microseconds()) / 1000
	same := func() bool {
		var vals [][]byte
		for i := range procs {
			r, err := cl.ask(ctx, i, DecisionRequest{Version: decisionVersion, Op: "state", Name: cfg.Name, Group: cfg.Group})
			if err != nil {
				return false
			}
			vals = append(vals, r.Value)
		}
		for _, v := range vals {
			if !bytes.Equal(v, vals[0]) {
				return false
			}
		}
		return true
	}
	// A majority's acceptance is all a change waits for: the member that was away has the newest value after the next change.
	_, err = cl.Read(ctx)
	mustOK(t, err)
	df228Emit(map[string]any{"members": n, "case": "restart of a killed member", "process_up_ms": up.Milliseconds(), "first_change_ms": firstMs, "all_hold_newest": same()})

	// Two proposers at once: how often they beat each other.
	other, _ := NewDecisionClient(cfg, base, nil)
	done := make(chan error)
	go func() {
		for i := range 100 {
			if _, err := other.Commit(ctx, "m0", 1, []PoolPart{{Kind: "tree", ID: one.ID, Generation: 1, Commitment: one.Commitment}}[:0], fmt.Sprint("o-", i)); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	measure("commit, two proposers at once", 100, func(i int) error { _, err := cl.Commit(ctx, "m0", 1, nil, fmt.Sprint("p-", i)); return err })
	mustOK(t, <-done)
	df228Emit(map[string]any{"members": n, "case": "the other proposer", "stats": other.Stats()})

	// A majority killed: nothing is decided, and no client claims it was.
	for _, p := range procs[:n/2+1] {
		p.kill()
	}
	short, stop := context.WithTimeout(ctx, 2*time.Second)
	_, err = cl.Commit(short, "m0", 1, bump(), "nomajority")
	stop()
	df228Emit(map[string]any{"members": n, "case": "majority killed", "refused": err != nil, "unknown": errors.Is(err, errDecisionUnknown) || errors.Is(err, context.DeadlineExceeded)})
	for _, p := range procs[:n/2+1] {
		df228Start(t, bin, p)
	}
	t0 = time.Now()
	v, err = cl.Read(ctx)
	mustOK(t, err)
	df228Emit(map[string]any{"members": n, "case": "majority back", "read_ms": time.Since(t0).Milliseconds(), "version": v.Version, "has_nomajority": v.has("nomajority")})
	_ = rand.N[int]
}
