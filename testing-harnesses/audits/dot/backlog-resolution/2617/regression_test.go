package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

type authorityObservation2617 struct {
	Generation       uint64
	Present          bool
	RecordGeneration uint64
}

func TestBacklogAuthorityGeneration2617(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if dir := os.Getenv("ZS_AUTH_GENERATION_CHILD_2617"); dir != "" {
		s, e := OpenStoreShared(dir)
		must(e)
		in := bufio.NewScanner(os.Stdin)
		enc := json.NewEncoder(os.Stdout)
		for in.Scan() {
			sha, e := decodeHexSHA256(in.Text())
			must(e)
			r, e := s.authLoad(sha)
			must(e)
			o := authorityObservation2617{Generation: s.auth.gen.Load(), Present: r != nil}
			if r != nil {
				o.RecordGeneration = r.Gen
			}
			must(enc.Encode(o))
		}
		must(in.Err())
		must(s.Close())
		os.Exit(0)
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	for _, group := range []bool{false, true} {
		t.Run(fmt.Sprintf("grouped=%v", group), func(t *testing.T) {
			oldWanted, oldExplicit := agWanted, agExplicit
			agWanted, agExplicit = group, group
			defer func() { agWanted, agExplicit = oldWanted, oldExplicit }()
			dir := t.TempDir()
			s, e := openStoreWith(dir, true, true, true)
			must(e)
			defer s.Close()
			must(s.CreateBucket("fixture"))
			bodies := [][]byte{raw[:128<<10], raw[1<<20 : (1<<20)+(128<<10)]}
			var objs []authObj
			for i, b := range bodies {
				key := fmt.Sprintf("item-%d", i)
				_, e = s.PutObject("fixture", key, b, "", nil)
				must(e)
				_, m, e := s.HeadObject("fixture", key)
				must(e)
				objs = append(objs, authObj{sha: sha256.Sum256(b), man: m, bucket: "fixture", key: key})
			}
			must(s.authEnsurePin(&objs[0]))
			if s.agOn() != group {
				t.Fatal("fixture layout")
			}
			if r, e := s.authLoad(objs[1].sha); e != nil || r != nil {
				t.Fatal("initial absent", e, r)
			}
			exe, e := os.Executable()
			must(e)
			c := exec.Command(exe, "-test.run", "^TestBacklogAuthorityGeneration2617$")
			env := os.Environ()
			if group {
				env = append(env, "ZEROS3_RECORD_GROUPS=1")
			} else {
				env = append(env, "ZEROS3_RECORD_GROUPS=0")
			}
			c.Env = append(env, "ZS_AUTH_GENERATION_CHILD_2617="+dir)
			in, e := c.StdinPipe()
			must(e)
			out, e := c.StdoutPipe()
			must(e)
			var stderr bytes.Buffer
			c.Stderr = &stderr
			must(c.Start())
			defer func() { in.Close(); c.Wait() }()
			dec := json.NewDecoder(out)
			observe := func() authorityObservation2617 {
				_, e := fmt.Fprintf(in, "%x\n", objs[1].sha)
				must(e)
				var o authorityObservation2617
				if e = dec.Decode(&o); e != nil {
					t.Fatal("shared child", e, stderr.String())
				}
				return o
			}
			before := observe()
			repeat := observe()
			if before.Present || before != repeat {
				t.Fatal("initial miss", before, repeat)
			}
			g0 := s.auth.gen.Load()
			must(s.authEnsurePin(&objs[1]))
			g1 := s.auth.gen.Load()
			positive := observe()
			if !positive.Present || positive.RecordGeneration != 1 || g1 <= g0 {
				t.Fatal("published native pin not visible", positive, g0, g1)
			}
			_, body, e := s.GetObject("fixture", "item-1")
			must(e)
			if !bytes.Equal(body, bodies[1]) {
				t.Fatal("native pin read")
			}
			must(s.AuthorityRevert(objs[1].sha))
			g2 := s.auth.gen.Load()
			after := observe()
			if after.Present || g2 <= g1 {
				t.Fatal("retire not visible", after, g1, g2)
			}
			_, body, e = s.GetObject("fixture", "item-1")
			must(e)
			if !bytes.Equal(body, bodies[1]) {
				t.Fatal("native CDC after retire")
			}
			if positive.Generation != before.Generation || after.Generation != before.Generation {
				t.Logf("shared generation changed locally: %d/%d/%d", before.Generation, positive.Generation, after.Generation)
			}
			must(in.Close())
			if e = c.Wait(); e != nil {
				t.Fatal(e, stderr.String())
			}
			t.Logf("actual cross-process grouped=%v owner generation=%d/%d/%d shared generation=%d/%d/%d visibility absent/present/absent exact", group, g0, g1, g2, before.Generation, positive.Generation, after.Generation)
			verify, e := s.Verify(true)
			must(e)
			if !verify.OK() {
				t.Fatal(verify.Issues)
			}
		})
	}
}
