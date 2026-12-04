package main

import (
	"bufio"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// df37CorpusFixture (DF37 bench, ZEROS3_DF37_CORPUS=<panel dir with
// manifest.tsv>) loads the versioned ("V") members of a pinned public panel:
// each member name before "@" is a key, its versions in manifest order. The
// first 70% of each key's versions form the fixture (older ones are history);
// the writer then PUTs the remaining versions in order, and after those the
// members of the ZEROS3_DF37_POOL families (>= 4 KiB, manifest order, cycled)
// over random keys, or without a pool an incompressible 256 KiB control body. Families are filtered by
// ZEROS3_DF37_FAMILIES (comma list, empty: all). Every body is held for the
// readers' admissibility check.
func df37CorpusFixture(t *testing.T, s *Store, load *df31Load, dir string) int64 {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "manifest.tsv"))
	mustOK(t, err)
	defer f.Close()
	want := map[string]bool{}
	for _, x := range strings.Split(os.Getenv("ZEROS3_DF37_FAMILIES"), ",") {
		if x != "" {
			want[x] = true
		}
	}
	pool := map[string]bool{}
	for _, x := range strings.Split(os.Getenv("ZEROS3_DF37_POOL"), ",") {
		if x != "" {
			pool[x] = true
		}
	}
	var poolFiles []string
	vers := map[string][]string{}
	var order []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		if len(c) >= 6 && pool[c[0]] && c[2] != "V" {
			if n, _ := strconv.Atoi(c[4]); n >= 4096 {
				poolFiles = append(poolFiles, filepath.Join(dir, c[0], c[3]))
			}
		}
		if len(c) < 6 || c[2] != "V" || len(want) > 0 && !want[c[0]] {
			continue
		}
		at := strings.LastIndex(c[3], "@")
		if at <= 0 {
			continue
		}
		key := c[0] + "/" + c[3][:at]
		if _, ok := vers[key]; !ok {
			order = append(order, key)
		}
		vers[key] = append(vers[key], filepath.Join(dir, c[0], c[3]))
	}
	var logical int64
	var later [][2]string
	for _, key := range order {
		v := vers[key]
		if len(v) < 2 {
			continue
		}
		cut := max(1, len(v)*7/10)
		for _, path := range v[:cut] {
			body, err := os.ReadFile(path)
			mustOK(t, err)
			_, err = s.PutObject("b", key, body, "application/octet-stream", nil)
			mustOK(t, err)
			logical += int64(len(body))
			load.bodies[key] = [][]byte{body}
		}
		load.keys = append(load.keys, key)
		for _, path := range v[cut:] {
			later = append(later, [2]string{key, path})
		}
	}
	if len(load.keys) == 0 {
		t.Fatal("corpus: no versioned members")
	}
	load.maxOff = map[string]int{}
	for _, k := range load.keys {
		load.maxOff[k] = max(1, len(load.bodies[k][0])/4)
	}
	rng := rand.New(rand.NewPCG(37, 37))
	load.next = func(i int) (string, []byte) {
		if i < len(later) {
			body, err := os.ReadFile(later[i][1])
			if err == nil {
				return later[i][0], body
			}
		}
		key := load.keys[rng.IntN(len(load.keys))]
		if len(poolFiles) > 0 { // authentic bytes overwriting a key (unrelated history)
			if body, err := os.ReadFile(poolFiles[(i-len(later))%len(poolFiles)]); err == nil {
				return key, body
			}
		}
		body := make([]byte, 256<<10)
		for j := range body {
			body[j] = byte(rng.Uint32())
		}
		return key, body
	}
	t.Logf("corpus %s: %d keys, %d fixture bytes, %d later versions, pool %d", dir, len(load.keys), logical, len(later), len(poolFiles))
	return logical
}
