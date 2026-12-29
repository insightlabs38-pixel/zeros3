package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeStreamingArchLeads3814(t *testing.T) {
	var rows []struct {
		Name, Path string
		Size       int64
		WireSHA    string `json:"wire_sha"`
		RawSHA     string `json:"raw_sha"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3814/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			wire, e := os.ReadFile(r.Path)
			if e != nil {
				t.Fatal(e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(wire)) != r.WireSHA {
				t.Fatal("wire SHA")
			}
			h := sha256.New()
			q, e := DecodeXZSingleStream(context.Background(), bytes.NewReader(wire), int64(len(wire)), r.Size, 4<<20, patchMaxDict, r.RawSHA, h)
			if e != nil || q.Decoded != r.Size || fmt.Sprintf("%x", q.SHA256) != r.RawSHA || fmt.Sprintf("%x", h.Sum(nil)) != r.RawSHA {
				t.Fatal(q, e)
			}
			t.Logf("real wire=%d raw=%d blocks=%d check=%d", len(wire), q.Decoded, q.Blocks, q.Check)
		})
	}
}

// Exact original official filtered stage bytes at varying feed boundaries.
// Compare full data, bounded carry, and input digest; no giant stream claim.
func TestBacklogNativeArchStage3814(t *testing.T) {
	var rows []struct {
		Arch, Name, Raw, Filtered string
		Start                     uint32
		RawSHA                    string `json:"raw_sha"`
		FilteredSHA               string `json:"filtered_sha"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3620/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	count := 0
	for _, x := range rows {
		raw, e := os.ReadFile(x.Raw)
		if e != nil {
			t.Fatal(e)
		}
		pre, e := os.ReadFile(x.Filtered)
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(pre)) != x.FilteredSHA {
			t.Fatal("filtered source SHA")
		}
		id := byte(10)
		if x.Arch == "riscv64" {
			id = 11
		}
		for _, n := range []int{1, 3, 7, 8, 31, 127, 4096, 65536} {
			var out bytes.Buffer
			pipe := xzStreamLeadWriter{stages: []xzStreamLead{{id: id, position: x.Start}}, out: &out}
			for i := 0; i < len(pre); {
				k := min(n, len(pre)-i)
				m, e := pipe.Write(pre[i : i+k])
				if e != nil || m != k || pipe.stages[0].used > 7 || cap(pipe.stages[0].scratch) > (64<<10)+7 {
					t.Fatal(x.Name, n, e, m)
				}
				i += k
			}
			if e = pipe.finish(); e != nil || pipe.emitted != int64(len(raw)) || !bytes.Equal(raw, out.Bytes()) || fmt.Sprintf("%x", sha256.Sum256(out.Bytes())) != x.RawSHA {
				t.Fatal(x.Name, n, e)
			}
			count++
		}
		if fmt.Sprintf("%x", sha256.Sum256(pre)) != x.FilteredSHA {
			t.Fatal("input mutated")
		}
	}
	if count != 96 {
		t.Fatal("arm count", count)
	}
	t.Logf("actual original ARM64/RISC-V filter stage %d exact fragment arms", count)
}
