package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogStructuredEmitCensus2488(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2488/data"
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	must(e)
	var rows []struct {
		Name                        string
		Columns, Groups, Rows, Size int
		SHA256, Source              string
	}
	must(json.Unmarshal(raw, &rows))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, q := range rows {
		body, e := os.ReadFile(filepath.Join(dir, q.Name))
		must(e)
		if len(body) != q.Size || fmt.Sprintf("%x", sha256.Sum256(body)) != q.SHA256 || q.Source != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
			t.Fatal("actual producer input")
		}
		var oracle *repObject
		var oracleMem map[[32]byte][]byte
		var oracleDescs map[[32]byte]*repDesc
		var oracleBudget repBudget
		for rep := 0; rep < 2; rep++ {
			order := []bool{false, true}
			if rep == 1 {
				order = []bool{true, false}
			}
			for _, instrument := range order {
				b := s.newRepBuilder(int64(len(body)), nil, nil)
				b.sink.Abort()
				b.src.mem = map[[32]byte][]byte{}
				b.sink = b.newSink()
				start := time.Now()
				var o *repObject
				var census emitCensus2488
				if instrument {
					o, e = b.encodeStructured2488(bytes.NewReader(body), int64(len(body)), repKindParquet, &census)
				} else {
					o, e = b.encodeStructured(bytes.NewReader(body), int64(len(body)), repKindParquet)
				}
				elapsed := time.Since(start)
				must(e)
				if oracle == nil {
					oracle = o
					oracleMem = b.src.mem
					oracleDescs = b.descs
					oracleBudget = b.budget
				}
				if !reflect.DeepEqual(oracle, o) || !reflect.DeepEqual(oracleMem, b.src.mem) || !reflect.DeepEqual(oracleDescs, b.descs) || oracleBudget != b.budget {
					t.Fatal("production sink/recipe/inspection divergence")
				}
				if instrument && (census.calls != census.duplicates+census.putCalls || census.bytes != census.duplicateBytes+census.putBytes || census.putCalls < len(o.Members)) {
					t.Fatal("actual duplicate write accounting", census, len(o.Members))
				}
				recipe := bytes.Clone(o.Recipe)
				for _, m := range o.Members {
					recipe = append(recipe, m.SHA[:]...)
				}
				get := func(id repPQID) ([]byte, error) {
					n, e := b.src.Size(id)
					if e != nil {
						return nil, e
					}
					p := make([]byte, n)
					_, e = b.src.ReadAt(id, p, 0)
					return p, e
				}
				var out bytes.Buffer
				must(repPQDecode(&out, recipe, get, repStructuredParquetLimits()))
				if !bytes.Equal(out.Bytes(), body) {
					t.Fatal("actual full structured original")
				}
				t.Logf("file=%s columns=%d groups=%d instrumented=%v repetition=%d callbackCalls=%d duplicateCalls=%d callbackLogicalBytes=%d dupLogicalBytes=%d actualPutCalls=%d uniquePutBytes=%d physicalMemRecords=%d members=%d wall=%s", q.Name, q.Columns, q.Groups, instrument, rep, census.calls, census.duplicates, census.bytes, census.duplicateBytes, census.putCalls, census.putBytes, len(b.src.mem), len(o.Members), elapsed)
				b.close()
			}
		}
	}
}
