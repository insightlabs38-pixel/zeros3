package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func TestBacklogSketch75Concurrent(t *testing.T) {
	root := os.Getenv("ZEROS3_SKETCH75_ROOT")
	paths, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(paths)
	if len(paths) < 2 {
		t.Fatal("actual source history absent")
	}
	var data [][]byte
	for _, path := range paths[:2] {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b[:min(len(b), 1<<20+63)])
	}
	p := rsDefaultParams()
	var w sync.WaitGroup
	for i := 0; i < 6; i++ {
		w.Go(func() {
			b := data[i%len(data)]
			sk := authFeatures(b, 16)
			fs, l := p.features(b)
			for j := 0; j < 3; j++ {
				if j%2 == 0 {
					a, e := authSketchAt(bytes.NewReader(b), int64(len(b)), 16)
					if e != nil || !slices.Equal(a, sk) {
						t.Error("plain", e)
					}
				} else {
					a, f, v, e := p.sketchFeaturesAt(bytes.NewReader(b), int64(len(b)), 16)
					if e != nil || !slices.Equal(a, sk) || !slices.Equal(f, fs) || v != l {
						t.Error("combined", e)
					}
				}
			}
		})
	}
	w.Wait()
}
