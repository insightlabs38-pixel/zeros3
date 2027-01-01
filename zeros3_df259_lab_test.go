//go:build df259lab

package main

import (
	"os"
	"runtime/pprof"
	"strings"
	"testing"
	"time"
)

// DF259_LAB is a directory as code/prep.py makes it, DF259_FILES queries separated by commas; each runs DF259_N times in this process.
func TestDF259Lab(t *testing.T) {
	dir := os.Getenv("DF259_LAB")
	s, err := OpenStoreShared(dir + "/store")
	mustOK(t, err)
	defer s.Close()
	b, err := os.ReadFile(dir + "/from.txt")
	mustOK(t, err)
	from := map[string]SQLFrom{}
	for _, l := range strings.Fields(string(b)) {
		name, f, err := sqlParseFrom(l, func(id string) (string, error) {
			if _, err := s.RecordsRootAt(id, 0); err != nil {
				return "table", nil
			}
			return "records", nil
		})
		mustOK(t, err)
		from[name] = f
	}
	if p := os.Getenv("DF259_PROFILE"); p != "" {
		f, err := os.Create(p)
		mustOK(t, err)
		mustOK(t, pprof.StartCPUProfile(f))
		defer pprof.StopCPUProfile()
	}
	for _, file := range strings.Split(os.Getenv("DF259_FILES"), ",") {
		q, err := os.ReadFile(file)
		mustOK(t, err)
		var l []string
		for range 5 {
			at, first, n := time.Now(), time.Duration(0), 0
			_, err := s.SQL(t.Context(), &SQLRequest{Version: sqlVersion, SQL: string(q), From: from}, func(*SQLHead) error { return nil }, func([]byte) error {
				if n++; n == 1 {
					first = time.Since(at)
				}
				return nil
			})
			mustOK(t, err)
			l = append(l, time.Since(at).Round(time.Millisecond).String()+" (first row "+first.Round(time.Millisecond).String()+")")
		}
		t.Logf("%s: %s", file, strings.Join(l, ", "))
	}
}
