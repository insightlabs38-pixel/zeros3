//go:build df41

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestDF41FamilyCost plans each family (DF41_FAMS, comma separated key prefixes) of DF41_STORE alone with
// the serve policy (no apply, no plan cache reuse across families): CPU against modeled saving.
func TestDF41FamilyCost(t *testing.T) {
	root := os.Getenv("DF41_STORE")
	if root == "" {
		t.Skip()
	}
	s, err := OpenStore(root)
	mustOK(t, err)
	defer s.Close()
	for _, f := range strings.Split(os.Getenv("DF41_FAMS"), ",") {
		pol := defaultServeOptimizePolicy()
		pol.Apply, pol.Bucket, pol.Prefix = false, "b", f+"/"
		c0 := fb13CPU()
		rep, err := s.AuthorityOptimize(t.Context(), pol)
		mustOK(t, err)
		b, _ := json.Marshal(map[string]any{"fam": f, "live": rep.Live, "cdc": rep.CDCOnly.Bytes, "planned": rep.Planned.Bytes,
			"saving": rep.CDCOnly.Bytes - rep.Planned.Bytes, "cpu_s": (fb13CPU() - c0).Seconds(), "encodes": rep.Encodes, "work": rep.WorkBytes})
		fmt.Println("DF41_FAM " + string(b))
	}
}
