package dvproof

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type fixture struct {
	Name, Path   string
	Ranges       [][2]uint64
	Count        uint64
	ParquetBytes int
}
type countingReader struct {
	*bytes.Reader
	calls, largest int
}

func (r *countingReader) ReadAt(b []byte, off int64) (int, error) {
	r.calls++
	r.largest = max(r.largest, len(b))
	return r.Reader.ReadAt(b, off)
}
func TestBoundedProof1960(t *testing.T) {
	dir := "/tmp/zs-resume/studies/1959/data"
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []fixture
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	var refs []Reference
	offset := int64(4)
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			var last uint64
			if len(r.Ranges) > 0 {
				last = r.Ranges[len(r.Ranges)-1][1] - 1
			}
			dataRows := int64(-1)
			if last < 1<<63-1 {
				dataRows = int64(last + 1)
			}
			for _, kind := range []string{"native", "external"} {
				b, e := os.ReadFile(filepath.Join(dir, r.Name+"."+kind+".dv"))
				if e != nil {
					t.Fatal(e)
				}
				count, top, e := DVProof(bytes.NewReader(b), int64(len(b)), r.Count, dataRows)
				if e != nil || count != r.Count || top != last {
					t.Fatal("actual independent blob proof", kind, count, top, e)
				}
				if _, _, e = DVProof(bytes.NewReader(b), int64(len(b)), r.Count+1, dataRows); e == nil {
					t.Fatal("incorrect expected cardinality")
				}
				if r.Count > 0 && dataRows >= 0 {
					if _, _, e = DVProof(bytes.NewReader(b), int64(len(b)), r.Count, int64(last)); e == nil {
						t.Fatal("outside actual file rows")
					}
				}
				if kind == "external" {
					continue
				}
				p, e := os.ReadFile(filepath.Join(dir, r.Name+".native.puffin"))
				if e != nil {
					t.Fatal(e)
				}
				ref := Reference{r.Path, 4, int64(len(b)), r.Count, dataRows}
				reader := &countingReader{Reader: bytes.NewReader(p)}
				if e = PuffinProof(reader, int64(len(p)), 64<<20, []Reference{ref}); e != nil {
					t.Fatal(e)
				}
				bad := ref
				bad.Path += ".other"
				if e = PuffinProof(bytes.NewReader(p), int64(len(p)), 64<<20, []Reference{bad}); e == nil {
					t.Fatal("wrong referenced path")
				}
				bad = ref
				bad.Offset++
				if e = PuffinProof(bytes.NewReader(p), int64(len(p)), 64<<20, []Reference{bad}); e == nil {
					t.Fatal("wrong blob offset")
				}
				bad = ref
				bad.Length--
				if e = PuffinProof(bytes.NewReader(p), int64(len(p)), 64<<20, []Reference{bad}); e == nil {
					t.Fatal("wrong blob length")
				}
				if r.ParquetBytes > 0 && r.Count > 0 {
					ref.Offset = offset
					offset += ref.Length
					refs = append(refs, ref)
				}
				result := testing.Benchmark(func(bn *testing.B) {
					bn.ReportAllocs()
					for i := 0; i < bn.N; i++ {
						if _, _, e := DVProof(bytes.NewReader(b), int64(len(b)), r.Count, dataRows); e != nil {
							bn.Fatal(e)
						}
					}
				})
				t.Logf("positions=%d blob=%d largest=%d puffin_reads=%d largest_read=%d CPU_proxy_ns=%d alloc=%d", r.Count, len(b), last, reader.calls, reader.largest, result.NsPerOp(), result.AllocedBytesPerOp())
			}
		})
	}
	b, e := os.ReadFile(filepath.Join(dir, "actual-multi.native.puffin"))
	if e != nil {
		t.Fatal(e)
	}
	if len(refs) != 3 {
		t.Fatal("actual independent references")
	}
	if e = PuffinProof(bytes.NewReader(b), int64(len(b)), 64<<20, refs); e != nil {
		t.Fatal(e)
	}
	// Old unused blobs are permitted; current manifest references select offset.
	for _, r := range refs {
		if e = PuffinProof(bytes.NewReader(b), int64(len(b)), 64<<20, []Reference{r}); e != nil {
			t.Fatal(e)
		}
	}
	if e = PuffinProof(bytes.NewReader(b), int64(len(b)), 64<<20, append(refs, refs[0])); e != nil {
		t.Fatal("identical historic duplicate", e)
	}
	bad := refs[0]
	bad.Cardinality++
	if e = PuffinProof(bytes.NewReader(b), int64(len(b)), 64<<20, append(refs, bad)); e == nil {
		t.Fatal("conflicting historic reference")
	}
	t.Log(fmt.Sprintf("three actual live vectors validated by independent offset/length/path and count, unused historical blobs allowed"))
}
