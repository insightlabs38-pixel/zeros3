package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func ma2017Publish(s *Store, p packInfo, open func() (io.ReadCloser, error)) error {
	if e := s.space.spare(filepath.Dir(p.path), p.size, 1); e != nil {
		return e
	}
	in, e := open()
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.CreateTemp(tierTmpDir(s.root, p.tier), "recall-audit-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(out.Name())
	if _, e = io.Copy(out, in); e == nil {
		e = out.Sync()
	}
	if ce := out.Close(); e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	pi, _, e := verifyPackFile(out.Name())
	if e != nil {
		return e
	}
	if pi.id != p.id {
		return fmt.Errorf("verified pack %s != %s", pi.id, p.id)
	}
	if e = s.fds.unlinked(func() error { return os.Rename(out.Name(), p.path) }, p.path); e != nil {
		return e
	}
	return syncDir(filepath.Dir(p.path))
}
func ma2017Grouped(s *Store) (RemoteRecallReport, error) {
	width := min(remoteScanWindow, remoteMaxGetBytes)
	if remoteIndexRemote || width < 64<<10 {
		return s.remoteRecall(nil, true)
	}
	groups := map[string][]ma2017RecallMember{}
	var fallback []string
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil {
			if strings.HasPrefix(b.side.Key, "bundles/") {
				groups[b.side.Key] = append(groups[b.side.Key], ma2017RecallMember{p, b.side})
			} else {
				fallback = append(fallback, p.id)
			}
		}
	}
	var rep RemoteRecallReport
	var keys []string
	for k := range groups {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		members := groups[k]
		plan := planMA2017RecallGroup(members, width)
		n := min(remoteRecallPacks, len(plan))
		if n < 1 {
			for _, m := range members {
				fallback = append(fallback, m.pack.id)
			}
			continue
		}
		charge := int64(n) * width
		if remoteScanHeld.Add(charge) > remoteScanBudget {
			remoteScanHeld.Add(-charge)
			for _, m := range members {
				fallback = append(fallback, m.pack.id)
			}
			continue
		}
		e := func() error {
			defer remoteScanHeld.Add(-charge)
			rs, e := remoteStoreFor(s.root)
			if e != nil {
				return e
			}
			rs.noteObject(members[0].side)
			ctx, cancel := context.WithCancel(remoteBackgroundCtx)
			c := &ma2017RecallCursor{st: rs, side: members[0].side, ctx: ctx, cancel: cancel, wins: plan, slots: make([]ma2017RecallSlot, n)}
			defer func() { c.cancel(); c.wg.Wait() }()
			for i := range c.slots {
				c.slots[i].data = make([]byte, width)
				c.start(i)
			}
			for _, m := range members {
				if e := ma2017Publish(s, m.pack, func() (io.ReadCloser, error) { return openMA2017RecallInput(m, c) }); e != nil {
					return e
				}
				rep.Packs++
				rep.Bytes += m.pack.size
			}
			return nil
		}()
		if e != nil {
			return rep, e
		}
	}
	if len(fallback) > 0 {
		more, e := s.remoteRecall(fallback, true)
		rep.Packs += more.Packs
		rep.Bytes += more.Bytes
		if e != nil {
			return rep, e
		}
	}
	return rep, nil
}
func TestMA2017CurrentLocalRestoreGrouping(t *testing.T) {
	r := newDF22Remote(t)
	for _, shape := range []struct {
		name  string
		n     int
		below int64
	}{{"single", 8, 0}, {"dense", 32, 4 << 20}} {
		for _, ms := range []int{0, 15, 80} {
			for rep := range 3 {
				name := fmt.Sprintf("%s-%d-r%d", shape.name, ms, rep)
				t.Run(name, func(t *testing.T) {
					dir, want := df38Setup(t, r, name, shape.n, shape.below)
					var get atomic.Int64
					p := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
						if q.Method == http.MethodGet && q.Header.Get("Range") != "" {
							get.Add(1)
							time.Sleep(time.Duration(ms) * time.Millisecond)
						}
						df38Forward(w, q, r.url)
					}))
					defer p.Close()
					df38Repoint(t, dir, p.URL)
					base := t.TempDir()
					art := filepath.Join(base, "artifact")
					df38Backup(t, dir, art)
					for _, candidate := range []bool{rep%2 != 0, rep%2 == 0} {
						ma2017RestoreHook = nil
						if candidate {
							ma2017RestoreHook = ma2017Grouped
						}
						started := get.Load()
						now := time.Now()
						out := filepath.Join(base, fmt.Sprint(candidate))
						report, e := RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: out, Mode: "local"})
						elapsed, n := time.Since(now), get.Load()-started
						ma2017RestoreHook = nil
						if e != nil || report.RecalledPacks != shape.n {
							t.Fatalf("restore %+v %v", report, e)
						}
						wantGets := int64(shape.n)
						if shape.name == "dense" && candidate {
							wantGets = 9
						}
						if n != wantGets {
							t.Fatalf("GETs got %d want %d", n, wantGets)
						}
						if _, e := os.Stat(filepath.Join(out, remoteConfigName)); !os.IsNotExist(e) {
							t.Fatalf("local restore depends on remote: %v", e)
						}
						df38Read(t, out, want)
						t.Logf("MA2017 row %s candidate=%t exact=%d gets=%d recalled_bytes=%d total_ms=%.2f", name, candidate, len(want), n, report.RecalledBytes, float64(elapsed)/float64(time.Millisecond))
					}
				})
			}
		}
	}
}
