package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type refgetIdentity5002 struct {
	ID     string
	Length int64
}
type refgetBinding5002 struct {
	Tree, Commitment, Root, Contig string
	Generation                     uint64
	Identity                       refgetIdentity5002
}

func refgetFile5002(t *testing.T, p string) refgetIdentity5002 {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(p, ".gz") {
		g, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		defer g.Close()
		r = g
	}
	h := sha512.New()
	var n int64
	headers := 0
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		b := sc.Bytes()
		if len(b) > 0 && b[0] == '>' {
			headers++
			if headers > 1 {
				t.Fatal("ambiguous sequence")
			}
			continue
		}
		seq := make([]byte, 0, len(b))
		for _, c := range b {
			if c >= 'a' && c <= 'z' {
				c -= 32
			}
			if c >= 'A' && c <= 'Z' {
				seq = append(seq, c)
			}
		}
		h.Write(seq)
		n += int64(len(seq))
	}
	if e = sc.Err(); e != nil || n == 0 {
		t.Fatal(n, e)
	}
	return refgetIdentity5002{"SQ." + base64.RawURLEncoding.EncodeToString(h.Sum(nil)[:24]), n}
}

// An explicitly supplied alias identity and preverified binding, not a production endpoint.
func queryRefget5002(ctx context.Context, s *Store, b refgetBinding5002, alias refgetIdentity5002, start, end int64) ([]byte, error) {
	if alias != b.Identity || b.Generation == 0 || b.Commitment == "" || start < 0 || end < start || end > alias.Length {
		return nil, fmt.Errorf("identity or coordinate mismatch")
	}
	if start == end {
		g, e := s.ivOpen(b.Tree, b.Generation)
		if e != nil {
			return nil, e
		}
		defer g.close()
		if e = g.commitment(b.Commitment); e != nil {
			return nil, e
		}
		if g.head.Root != b.Root {
			return nil, fmt.Errorf("logical root mismatch")
		}
		return nil, nil
	}
	var out bytes.Buffer
	r, e := s.IntervalsQuery(ctx, IntervalsQuery{Tree: b.Tree, Generation: b.Generation, Commitment: b.Commitment, Regions: []string{fmt.Sprintf("%s:%d-%d", b.Contig, start+1, end)}}, &out)
	if e != nil {
		return nil, e
	}
	if r.Root != b.Root {
		return nil, fmt.Errorf("logical root mismatch")
	}
	return out.Bytes(), nil
}
func TestIntervalRefgetAlias5002(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_REFGET5001")
	f, e := os.Open(os.Getenv("ZS_REFGET_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type source struct {
		Kind, File, Refget string
		Length             int64
	}
	type region struct {
		Assembly, Reference string
		Start, End          int64
		Overlap             []string
	}
	src := map[string]refgetIdentity5002{}
	regions := map[string][]region{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var x source
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		switch x.Kind {
		case "source":
			src[x.File] = refgetIdentity5002{x.Refget, x.Length}
		case "region":
			var r region
			if e = json.Unmarshal(sc.Bytes(), &r); e != nil {
				t.Fatal(e)
			}
			regions[r.Assembly] = append(regions[r.Assembly], r)
		}
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
	if len(src) != 8 {
		t.Fatal(src)
	}
	for name, want := range src {
		if got := refgetFile5002(t, filepath.Join(root, name)); got != want {
			t.Fatal(name, got, want)
		}
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("lab"); e != nil {
		t.Fatal(e)
	}
	for _, assembly := range []string{"hg38", "mm10"} {
		t.Run(assembly, func(t *testing.T) {
			data, e := os.ReadFile(filepath.Join(root, assembly+".bed"))
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.PutObject("lab", assembly, data, "text/plain", nil); e != nil {
				t.Fatal(e)
			}
			tree := newUUIDv7()
			lay := IntervalsLayout{Preset: "bed"}
			r, e := s.IntervalsChange(ctx, IntervalsChange{Version: intervalsAPI, Tree: tree, Create: true, Layout: &lay, Source: &ComposeSource{Bucket: "lab", Key: assembly}})
			if e != nil {
				t.Fatal(e)
			}
			v, e := s.IntervalsVerify(ctx, tree, r.Generation)
			if e != nil || !v.OK || v.Root != r.Root {
				t.Fatal(v, e)
			}
			id := src[assembly+"_chrM.fa.gz"]
			b := refgetBinding5002{Tree: tree, Generation: r.Generation, Commitment: r.Commitment, Root: r.Root, Contig: "chrM", Identity: id}
			aliases := []string{"NC_012920.1.fa", "ensembl_human_MT.txt"}
			if assembly == "mm10" {
				aliases = []string{"NC_005089.1.fa", "ensembl_mouse_MT.txt"}
			}
			count := 0
			for _, a := range aliases {
				for _, q := range regions[assembly] {
					out, e := queryRefget5002(ctx, s, b, src[a], q.Start, q.End)
					if e != nil {
						t.Fatal(e)
					}
					var names []string
					for _, line := range bytes.Split(bytes.TrimSpace(out), []byte{'\n'}) {
						if len(line) == 0 {
							continue
						}
						p := bytes.Split(line, []byte{'\t'})
						if len(p) < 4 {
							t.Fatal(string(line))
						}
						names = append(names, string(p[3]))
					}
					if !slices.Equal(names, q.Overlap) {
						t.Fatal(a, q, names)
					}
					count++
				}
			}
			for _, a := range []string{"hg19_chrM.fa.gz", "hg38_chrUn_KI270317v1.fa.gz"} {
				if _, e = queryRefget5002(ctx, s, b, src[a], 0, 1); e == nil {
					t.Fatal("same-name/wrong reference accepted", a)
				}
			}
			other := "mm10_chrM.fa.gz"
			if assembly == "mm10" {
				other = "hg38_chrM.fa.gz"
			}
			if _, e = queryRefget5002(ctx, s, b, src[other], 0, 1); e == nil {
				t.Fatal("other assembly accepted")
			}
			if _, e = queryRefget5002(ctx, s, b, id, 0, id.Length+1); e == nil {
				t.Fatal("coordinate budget")
			}
			bad := b
			bad.Commitment = strings.Repeat("0", 64)
			if _, e = queryRefget5002(ctx, s, bad, id, 0, 0); e == nil {
				t.Fatal("empty query wrong root")
			}
			if _, e = queryRefget5002(ctx, s, bad, id, 0, 1); e == nil {
				t.Fatal("wrong commitment")
			}
			t.Logf("assembly=%s tree=%s generation=%d commitment=%s root=%s alias_queries=%d refget=%s length=%d exact=true", assembly, tree, r.Generation, r.Commitment, r.Root, count, id.ID, id.Length)
		})
	}
}
