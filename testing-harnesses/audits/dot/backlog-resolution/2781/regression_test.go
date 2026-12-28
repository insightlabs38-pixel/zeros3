package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestBacklogConsumerMultiField2781(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2329/large-events.jsonl")
	must(e)
	m, e := os.ReadFile("/tmp/zs-resume/studies/2329/large-manifest.json")
	must(e)
	var meta struct {
		SHA string `json:"events_sha256"`
	}
	must(json.Unmarshal(m, &meta))
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != meta.SHA {
		t.Fatal("actual event identity")
	}
	lines := bytes.Split(raw, []byte("\n"))
	controls := [][]byte{[]byte(`{"key":"a","id":"one","t":12,"op":"put"}`), []byte(`{"key":"b","key":"c","id":"two","t":13,"op":"delete"}`), []byte(`{"k\u0065y":"é","id":"three","t":null,"op":"put"}`), []byte(`{"key":null,"id":"missing"}`), []byte(`{"key":"","id":"","t":"14","op":null}`), []byte(`{"key":{"x":1},"id":[1,2],"t":15,"op":"put"}`), []byte(`{"key":"broken"`), []byte(`null`), []byte(`[]`), []byte(`"string"`), []byte(`{"key":"a","id":"one","t":99,"op":"delete"}`), []byte(`{"other":{"x":["\"", {"a":2}]},"key":"abc","id":"four","op":"put","t":3}`), []byte(`{"key":"a","id":"five","key":null,"t":99}`), []byte(`{"key":"x","é":2,"id":"six","t":3}`), nil}
	lines = append(lines, controls...)
	type receipt struct {
		p        ConsumeProgress
		put, add map[string][]byte
	}
	var want [2]receipt
	fns := []func(*consumeState, int64, []byte) error{stockConsumeApply2778, validatedApply2781, fusedApply2781}
	rule := ConsumeRule{Key: "key", ID: "id", Time: "t", TimeFormat: "unix", Delete: "op=delete"}
	for rep, arm := range []int{0, 1, 2, 2, 1, 0} {
		s, e := newConsumeState(ConsumeProgress{Version: 1, Rule: rule, Shards: 256}, nil)
		must(e)
		off := int64(0)
		for round := 0; round < 2; round++ {
			at := time.Now()
			for _, line := range lines {
				must(fns[arm](s, off, line))
				off += int64(len(line) + 1)
			}
			elapsed := time.Since(at)
			put, add, e := s.files(true)
			must(e)
			r := receipt{s.p, put, add}
			if rep == 0 {
				want[round] = r
			} else if !reflect.DeepEqual(want[round], r) {
				t.Fatal("exact actual state/id/progress", rep, round)
			}
			t.Logf("actual native consumer arm=%d rep=%d phase=%d lines=%d elapsed=%s counts=%+v", arm, rep, round, len(lines), elapsed, s.p.Counts)
		}
	}
	for _, r := range []ConsumeRule{{Key: "meta.key", ID: "meta.id", Time: "meta.t", TimeFormat: "unix", Delete: "meta.op=delete"}, {Key: "meta.key", ID: "m.id", Delete: "meta.op=delete"}, {Key: "key"}} {
		var expected receipt
		for j, fn := range fns {
			s, e := newConsumeState(ConsumeProgress{Version: 1, Rule: r, Shards: 16}, nil)
			must(e)
			for i, line := range controls {
				nested := []byte(fmt.Sprintf("{\"meta\":%s,\"m\":%s}", line, line))
				must(fn(s, int64(i), nested))
				must(fn(s, int64(i+100), line))
			}
			p, a, e := s.files(true)
			must(e)
			got := receipt{s.p, p, a}
			if j == 0 {
				expected = got
			} else if !reflect.DeepEqual(expected, got) {
				t.Fatal("exact nested/mixed optional field controls", r, j)
			}
		}
	}
}
