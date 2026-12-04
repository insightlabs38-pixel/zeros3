package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Generations. Every invocation is a run with a unique id and a directory runs/<id> holding its journal. While the
// runner lives it holds an exclusive flock on runs/<id>/alive.lock; the kernel drops it when the process dies, even
// by SIGKILL, so "is the owner of this run alive" is answered without trusting PIDs or timestamps.
//
// Test processes carry T1RUN_CACHE and T1RUN_RUN in their environment and die with the runner (Pdeathsig). Helpers they
// start stay in the test's process group. At start a runner kills the process groups of processes that carry this
// cache's marker for a run whose owner is dead, and nothing else: unrelated processes, and those of live runs, are
// never touched.
//
// Results for one identity are written by one runner at a time: a run holds results/<identity>/.lock for its whole
// life, and a second run of the same identity waits for it, then reuses what the first one published.

type runCtx struct {
	id    string
	dir   string
	alive *os.File
	jmu   sync.Mutex
	jf    *os.File
}

func newRunID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return time.Now().UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b)
}

func startRun(cache string) *runCtx {
	r := &runCtx{id: newRunID()}
	r.dir = filepath.Join(cache, "runs", r.id)
	must(os.MkdirAll(r.dir, 0o755))
	f, err := os.OpenFile(filepath.Join(r.dir, "alive.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	must(err)
	must(syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB))
	fmt.Fprintf(f, "%d\n", os.Getpid())
	r.alive = f
	jf, err := os.OpenFile(filepath.Join(r.dir, "attempts.jsonl"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	must(err)
	r.jf = jf
	return r
}

// journal appends one attempt record and syncs it: a run killed at any point leaves every finished attempt on disk.
func (r *runCtx) journal(v any) {
	b, _ := json.Marshal(v)
	r.jmu.Lock()
	defer r.jmu.Unlock()
	if _, err := r.jf.Write(append(b, '\n')); err == nil {
		r.jf.Sync()
	} else {
		fmt.Fprintln(os.Stderr, "t1run: journal write:", err)
	}
}

// runAlive reports whether the runner of run id (under cache) still holds its alive lock.
func runAlive(cache, id string) bool {
	f, err := os.OpenFile(filepath.Join(cache, "runs", id, "alive.lock"), os.O_RDWR, 0)
	if err != nil {
		return false // no run directory: the run that marked the process is gone
	}
	defer f.Close()
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return true
	}
	syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	return false
}

// sweepOrphans kills the process groups left by dead runs of this cache. It returns what it killed.
func sweepOrphans(cache, self string) []string {
	ents, _ := os.ReadDir("/proc")
	mark := []byte("T1RUN_CACHE=" + cache + "\x00")
	alive := map[string]bool{}
	var killed []string
	mypg := syscall.Getpgrp()
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == os.Getpid() {
			continue
		}
		env, err := os.ReadFile("/proc/" + e.Name() + "/environ")
		if err != nil || !bytes.Contains(env, mark) {
			continue
		}
		run := ""
		for _, kv := range bytes.Split(env, []byte{0}) {
			if v, ok := bytes.CutPrefix(kv, []byte("T1RUN_RUN=")); ok {
				run = string(v)
			}
		}
		if run == "" || run == self {
			continue
		}
		a, seen := alive[run]
		if !seen {
			a = runAlive(cache, run)
			alive[run] = a
		}
		if a {
			continue
		}
		pg, err := syscall.Getpgid(pid)
		if err == nil && pg > 1 && pg != mypg {
			syscall.Kill(-pg, syscall.SIGKILL)
			killed = append(killed, fmt.Sprintf("pid %d (group %d) of dead run %s", pid, pg, run))
		} else {
			syscall.Kill(pid, syscall.SIGKILL)
			killed = append(killed, fmt.Sprintf("pid %d of dead run %s", pid, run))
		}
	}
	return killed
}

// lockIdentity takes the per-identity writer lock, waiting (with a notice) while another live run holds it.
func lockIdentity(resDir, run string, wait time.Duration) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(resDir, ".lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(wait)
	noted := false
	for {
		if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
			writeAtomic(filepath.Join(resDir, ".owner"), []byte(fmt.Sprintf("run %s pid %d\n", run, os.Getpid())))
			return f, nil
		}
		if wait >= 0 && time.Now().After(deadline) {
			owner, _ := os.ReadFile(filepath.Join(resDir, ".owner"))
			f.Close()
			return nil, fmt.Errorf("another runner holds this identity (%s)", strings.TrimSpace(string(owner)))
		}
		if !noted {
			owner, _ := os.ReadFile(filepath.Join(resDir, ".owner"))
			fmt.Fprintf(os.Stderr, "t1run: waiting for the runner of the same identity to finish (%s)\n", strings.TrimSpace(string(owner)))
			noted = true
		}
		time.Sleep(500 * time.Millisecond)
	}
}
