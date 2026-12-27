//go:build df221lab

package main

import (
	"bytes"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// TestDF221LabLookup times hits through a front end: results of 300 actions, each with four outputs and a tree.
func TestDF221LabLookup(t *testing.T) {
	c := df221New(t)
	_, url := c.front(nil)
	var keys []string
	for i := range 300 {
		files := map[string][]byte{}
		for j := range 4 {
			files[fmt.Sprintf("out/%d", j)] = bytes.Repeat([]byte(fmt.Sprintf("action %d output %d ", i, j)), 200+50*j)
		}
		for _, b := range files {
			df221Put(t, url, b)
		}
		key := df221Key(fmt.Sprint(i))
		if code, msg := df221Do(t, http.MethodPut, url+"/ac/"+key, df221Result(files, nil, nil, 0, "")); code != http.StatusOK {
			t.Fatalf("%d %s", code, msg)
		}
		keys = append(keys, key)
	}
	for round := range 3 {
		t0 := time.Now()
		for _, k := range keys {
			if code, _ := df221Do(t, http.MethodGet, url+"/ac/"+k, nil); code != http.StatusOK {
				t.Fatal(code)
			}
		}
		t.Logf("round %d: %v a lookup", round, time.Since(t0)/time.Duration(len(keys)))
	}
}
