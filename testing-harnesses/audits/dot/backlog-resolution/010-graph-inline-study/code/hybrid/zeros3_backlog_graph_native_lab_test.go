//go:build backloglab

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogGraphNativeFamilies(t *testing.T) {
	corpus := os.Getenv("ZEROS3_BACKLOG_GRAPH_CORPUS")
	if corpus == "" {
		t.Skip("explicit local corpus required")
	}
	files, e := os.ReadDir(filepath.Join(corpus, "v0"))
	mustOK(t, e)
	if len(files) < 12 {
		t.Fatal("insufficient corpus")
	}
	s, _ := df48Store(t)
	defer s.Close()
	df49Verify(t)
	first := map[string][]byte{}
	for epoch := 0; epoch < 3; epoch++ {
		for _, entry := range files {
			key := entry.Name()
			data, e := os.ReadFile(filepath.Join(corpus, fmt.Sprintf("v%d", epoch), key))
			mustOK(t, e)
			_, e = s.PutObject("b", key, data, "text/plain", nil)
			mustOK(t, e)
			if epoch == 0 {
				first[key] = data
			}
			// Force exact existing native pin/delta representation to
			// characterize the live graph, not optimizer selection.
			if epoch > 0 && !bytes.Equal(first[key], data) {
				df82Delta(t, s, first[key], data)
			}
			_, got, e := s.GetObject("b", key)
			mustOK(t, e)
			if !bytes.Equal(got, data) {
				t.Fatal("source bytes differ", key)
			}
		}
		rr, r := df49Mark(t, s, true)
		df82Check(t, s, fmt.Sprintf("auth source epoch %d", epoch), rr)
		shapes := map[string]int{}
		for sum := range s.graph.bodies.keys() {
			record, e := s.authLoad(sum)
			mustOK(t, e)
			own, e := s.authOwnChunks(record)
			mustOK(t, e)
			shapes[fmt.Sprintf("%d/%d", len(own), len(record.Bases))]++
		}
		t.Logf("epoch=%d graph=%s body-shapes=%v graph-est=%d", epoch, r.GraphMark, shapes, s.graph.bytes())
	}
	if s.graph.bodies.len() == 0 {
		t.Fatal("authority graph not exercised")
	}
	rr, _ := df49Mark(t, s, false)
	df82Check(t, s, "explicit scan", rr)
	if res, e := s.Verify(true); e != nil || !res.OK() {
		t.Fatalf("deep verify: %v", e)
	}
}
