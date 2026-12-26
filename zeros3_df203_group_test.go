package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// TestDF203GroupLifecycle: DF200 to DF203 in one store. Files outside packs are mended from a copy that is older than what rules ended since:
// that stays gone, and the rules, the store's marks and every later write stay (DF201 and lifecycle rules).
func TestDF203GroupLifecycle(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	open := func(dir string) *Store {
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		return s
	}
	s := open(root)
	l := newDF203Lab(t, s)
	l.want(200, "PUT", "/v", "")
	l.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	for i := range 6 {
		for k := range 40 {
			l.want(200, "PUT", fmt.Sprintf("/v/k%02d", k), string(df156Noise(uint64(i*100+k), 700)))
		}
	}
	for k := range 10 {
		l.want(204, "DELETE", fmt.Sprintf("/v/k%02d", k), "")
	}
	l.rules("v", df203Rule("", "<NoncurrentVersionExpiration><NoncurrentDays>1</NoncurrentDays><NewerNoncurrentVersions>1</NewerNoncurrentVersions></NoncurrentVersionExpiration>"),
		df203Rule("<Prefix>k3</Prefix>", "<Expiration><Days>1</Days></Expiration>"))
	mustOK(t, s.Close())
	mustOK(t, protectInit(root, protInitOptions{M: 2}))
	df156Sync(t, root)
	covered, err := os.Stat(filepath.Join(root, "journal", "visibility.log"))
	mustOK(t, err)

	// Without maintenance on, so that the copy stays the one from before the rules were carried out.
	s, err = openStoreWith(root, true, true, false)
	mustOK(t, err)
	l.serve(s)
	c, err := s.lifecycleOf("v")
	mustOK(t, err)
	rep, err := s.runLifecycle(t.Context(), "v", c, time.Now().Add(72*time.Hour), false, nil)
	if mustOK(t, err); rep.Rules[0].Versions != 30*4+10*5 || rep.Rules[1].Objects != 10 {
		t.Fatalf("%+v", rep)
	}
	l.want(200, "PUT", "/v/later", "written after the copy")
	want, rules := l.list("v"), c.text
	mustOK(t, s.Close())

	for name, rel := range map[string]string{"journal, start": "journal/visibility.log", "journal, before the rules": "journal/visibility.log", "FORMAT.json": "FORMAT.json"} {
		at := map[string]int64{"journal, start": 700, "journal, before the rules": covered.Size() - 900, "FORMAT.json": 40}[name]
		dir := df201Copy(t, root)
		df141Overwrite(t, filepath.Join(dir, rel), at, []byte("one bad sector"))
		s := open(dir) // mends
		if b, err := os.ReadFile(filepath.Join(dir, rel)); err != nil || bytes.Contains(b, []byte("one bad sector")) {
			t.Fatalf("%s: not mended: %v", name, err)
		}
		l.serve(s)
		if got := l.list("v"); !slices.Equal(got, want) {
			t.Fatalf("%s:\n%q\nwant\n%q", name, got, want)
		}
		c, err := s.lifecycleOf("v")
		mustOK(t, err)
		if c == nil || c.text != rules || !s.hasFeature(objectLifecycleFeature) {
			t.Fatalf("%s: the rules are gone", name)
		}
		if b := l.want(200, "GET", "/v/later", "").Body.String(); b != "written after the copy" {
			t.Fatalf("%s: %q", name, b)
		}
		rep, err := s.runLifecycle(t.Context(), "v", c, time.Now(), false, nil)
		if mustOK(t, err); rep.did() || rep.Skipped > 0 {
			t.Fatalf("%s: %+v", name, rep)
		}
		_, err = s.maintainOnline(t.Context(), defaultMaintOptions()) // what rules ended is collected, and a new copy made
		mustOK(t, err)
		if got := l.list("v"); !slices.Equal(got, want) {
			t.Fatalf("%s, collected: %q", name, got)
		}
		mustOK(t, s.Close())
		df158Verify(t, dir)
	}
}
