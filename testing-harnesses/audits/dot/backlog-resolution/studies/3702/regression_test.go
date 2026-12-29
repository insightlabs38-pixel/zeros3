package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeXZArch3702(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3702/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Arch, Path    string
		Size, Filter, Props int
		RawSHA              string `json:"raw_sha"`
		WireSHA             string `json:"wire_sha"`
	}
	if e = json.Unmarshal(b, &rows); e != nil || len(rows) != 26 {
		t.Fatal(e, len(rows))
	}
	for _, r := range rows {
		wire, e := os.ReadFile(r.Path)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(wire)) != r.WireSHA {
			t.Fatal("wire", r.Name, e)
		}
		out, _, e := n5XZSingle(wire, int64(r.Size))
		if e != nil || len(out) != r.Size || fmt.Sprintf("%x", sha256.Sum256(out)) != r.RawSHA {
			t.Fatal("native exact decode", r.Name, len(out), e)
		}
		t.Logf("actual official %s filter=%d properties=%d output=%d SHA=%s", r.Name, r.Filter, r.Props, r.Size, r.RawSHA)
	}
}
