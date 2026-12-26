package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestBacklogNativeDVProof1961(t *testing.T) {
	raw, e := os.ReadFile("/tmp/zs-resume/studies/1961/data/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	var cases []struct {
		Name    string
		Objects []struct {
			Path, File, SHA256 string
			Bytes              int
		}
	}
	if e = json.Unmarshal(raw, &cases); e != nil {
		t.Fatal(e)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			ok := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			ok(s.CreateBucket("table"))
			for _, v := range c.Objects {
				b, e := os.ReadFile(v.File)
				ok(e)
				if len(b) != v.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA256 {
					t.Fatal("actual fixture physical identity", v.Path)
				}
				_, e = s.PutObject("table", v.Path, b, "application/octet-stream", nil)
				ok(e)
			}
			cfg := s.viewClient()
			uri := "s3://table/metadata/v2.metadata.json"
			check, e := bergVerify(cfg, uri, true)
			switch c.Name {
			case "plain", "compressed":
				ok(e)
				if len(check.Problems) != 0 || check.DeletionVectors != 3 || check.Records != 21521 || check.Footers != 3 || check.Snapshots != 2 {
					t.Fatal("actual native deep vector proof", check)
				}
				t.Logf("case=%s actual data rows=%d snapshots=%d verified_vectors=%d data_footers=%d deep_bytes=%d", c.Name, check.Records, check.Snapshots, check.DeletionVectors, check.Footers, check.Read)
			case "duplicate-live":
				if !errors.Is(e, errBergDamaged) || !strings.Contains(e.Error(), "multiple deletion vectors") {
					t.Fatal("duplicate live vector not refused", e)
				}
			default:
				ok(e)
				if len(check.Problems) != 1 || !strings.Contains(check.Problems[0], "deletion vector proof") || check.DeletionVectors != 0 {
					t.Fatal("manifest/physical mismatch not reported", check)
				}
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
