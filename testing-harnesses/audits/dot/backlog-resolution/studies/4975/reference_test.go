package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestIntervalTabixReference4975(t *testing.T) {
	root := os.Getenv("ZS_INTERVAL4968")
	out := os.Getenv("ZS_TABIX4975_OUT")
	ctx := context.Background()
	for _, name := range []string{"hg38", "mm10"} {
		t.Run(name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			b, e := os.ReadFile(filepath.Join(root, name+".bed"))
			must(e)
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("lab"))
			_, e = s.PutObject("lab", "genes", b, "", nil)
			must(e)
			lay := IntervalsLayout{Preset: "bed"}
			tree := newUUIDv7()
			first, e := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &lay, Source: &ComposeSource{Bucket: "lab", Key: "genes"}})
			must(e)
			var cache map[ivbgCacheKey4975]*ivbgFragment4975
			gen := first.Generation
			for round := 0; round < 3; round++ {
				if round > 0 {
					// Real source-derived contiguous deletion of 10% of the remaining lines.
					var exp bytes.Buffer
					_, e = s.IntervalsExport(ctx, tree, gen, "", &exp, nil)
					must(e)
					lines := bytes.Split(bytes.TrimSuffix(exp.Bytes(), []byte{'\n'}), []byte{'\n'})
					var drop []string
					for _, line := range lines[len(lines)/4 : len(lines)/4+len(lines)/10] {
						drop = append(drop, string(line))
					}
					ch, e := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Expect: gen, Remove: drop})
					must(e)
					gen = ch.Generation
				}
				var raw, enc bytes.Buffer
				_, e = s.IntervalsExport(ctx, tree, gen, "", &raw, nil)
				must(e)
				idx, next, reused, read, e := ivbgExportReference4975(ctx, s, tree, gen, &enc, cache)
				must(e)
				cache = next
				if read != int64(raw.Len()) {
					t.Fatal("source proof bytes", read, raw.Len())
				}
				n := filepath.Join(out, name+"-"+string(rune('0'+round)))
				must(os.WriteFile(n+".bed", raw.Bytes(), 0600))
				must(os.WriteFile(n+".bed.gz", enc.Bytes(), 0600))
				must(os.WriteFile(n+".bed.gz.tbi", idx, 0600))
				sha := sha256.Sum256(raw.Bytes())
				t.Logf("name=%s round=%d sha=%s raw=%d bgzf=%d index=%d reused=%d read=%d", name, round, hex.EncodeToString(sha[:]), raw.Len(), enc.Len(), len(idx), reused, read)
			}
		})
	}
}

func TestIntervalTabixReferenceLayouts4975(t *testing.T) {
	ctx := context.Background()
	out := os.Getenv("ZS_TABIX4975_OUT")
	for _, fixture := range []struct{ name, preset, text string }{
		{"bed-control", "bed", "# header\nchr1\t10\t22\talpha\n# between\nchr1\t15\t40\tbeta\nchr1\t40\t40\tempty\nchr2\t5\t10\tgamma\n# trailer\n"},
		{"gff-control", "gff", "##gff-version 3\nchr1\tx\tgene\t11\t22\t.\t+\t.\tID=a\n# between\nchr1\tx\tgene\t16\t40\t.\t+\t.\tID=b\nchr2\tx\tgene\t6\t10\t.\t-\t.\tID=c\n# trailer\n"},
		{"vcf-control", "vcf", "##fileformat=VCFv4.3\n##INFO=<ID=END,Number=1,Type=Integer,Description=\"End position\">\n#CHROM\tPOS\tID\tREF\tALT\tQUAL\tFILTER\tINFO\nchr1\t11\ta\tA\tG\t.\tPASS\t.\nchr1\t16\tb\tA\t<DEL>\t.\tPASS\tEND=40\nchr2\t6\tc\tAAC\tA\t.\tPASS\t.\n"},
		{"outside-domain", "bed", "chr1\t536870912\t536870913\toutside\n"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("lab"))
			_, e = s.PutObject("lab", "f", []byte(fixture.text), "", nil)
			must(e)
			lay := IntervalsLayout{Preset: fixture.preset}
			tree := newUUIDv7()
			res, e := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &lay, Source: &ComposeSource{Bucket: "lab", Key: "f"}})
			must(e)
			var data bytes.Buffer
			ix, _, _, _, e := ivbgExportReference4975(ctx, s, tree, res.Generation, &data, nil)
			if fixture.name == "outside-domain" {
				if e == nil || data.Len() != 0 {
					t.Fatal("domain refusal", e, data.Len())
				}
				return
			}
			must(e)
			path := filepath.Join(out, fixture.name+"."+fixture.preset)
			must(os.WriteFile(path, []byte(fixture.text), 0600))
			must(os.WriteFile(path+".gz", data.Bytes(), 0600))
			must(os.WriteFile(path+".gz.tbi", ix, 0600))
		})
	}
}
