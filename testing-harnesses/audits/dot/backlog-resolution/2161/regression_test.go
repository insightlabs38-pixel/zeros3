package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeDatasetWrappedPrefix2161(t *testing.T) {
	check := func(b []byte) {
		t.Helper()
		a, ea := stockDatasetCatalog2161(b)
		c, ec := datasetCatalog(b)
		if fmt.Sprint(ea) != fmt.Sprint(ec) || !reflect.DeepEqual(a, c) {
			t.Fatalf("exact parser behavior for %.160s: stock=%v/%v candidate=%v/%v", b, len(a), ea, len(c), ec)
		}
	}
	for _, b := range []string{
		`{"refs":{"a":"x"},"version":1}`, `{"version":1,"refs":{"a":"x"}}`, `{"version":0,"refs":{"a":[ "s3://b/k",0,4]}}`,
		`{"refs":null}`, `{"refs":[]}`, `{"refs":{"a":"base64:AA=="}}`, `{"refs":{"a":"x"},"Version":2}`, `{"Refs":{"a":"x"},"refs":{"b":"y"}}`, `{"refs":{"a":"x"},"Refs":{"b":"y"}}`,
		`{"\u0072efs":{"a":"x"}}`, `{"version":1,"\u0072efs":{"a":"x"}}`, `{"version":1.0,"refs":{}}`, `{"version":-1,"refs":{}}`, `{"version":10,"refs":{}}`,
		`{"refs":{"a":"x"},"templates":{"a":"b"}}`, `{"refs":{"a":"x"},"gen":[1]}`, `{"refs":{"a":"x"},"gen":{}}`, `{"refs":{"a":"x"},"version":"1"}`, `{"refs":{"a":"x"},"unknown":[1,2]}`,
		`{"refs":[1],"refs":{"a":"x"}}`, `{"refs":{"a":"x"},"refs":null}`, `{"a":"x","b":["s3://b/k",1,2]}`, `{"refs":{"../bad":"x"}}`, `{"refs":{"a":[1,2]}}`, `{"refs":{"a":"base64:??"}}`, `{"refs":{"a":"x"}`, `null`, `[]`, `{}`,
	} {
		check([]byte(b))
	}
	for i := 0; i < 256; i++ {
		key := fmt.Sprintf("dir/%03d", i)
		for _, v := range []string{`"x"`, `["s3://b/k",0,0]`, `["s3://b/k"]`, `["s3://b/k",-1,0]`, `{"dtype":"x"}`} {
			check([]byte(fmt.Sprintf(`{"refs":{"%s":%s},"version":1}`, key, v)))
			check([]byte(fmt.Sprintf(`{"version":1,"refs":{"%s":%s}}`, key, v)))
		}
	}
	for _, file := range []string{"/tmp/zs-resume/studies/2131/fine-4096.json", "/tmp/zs-resume/studies/2131/mixed.json", "/tmp/zs-resume/studies/2117/native-catalog.json"} {
		b, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		var raw map[string]json.RawMessage
		if e = json.Unmarshal(b, &raw); e != nil {
			t.Fatal(e)
		}
		version := append([]byte(`{"version":1,"refs":`), raw["refs"]...)
		version = append(version, '}')
		plain := raw["refs"]
		for _, q := range []struct {
			name string
			b    []byte
		}{{"actual", b}, {"version-first", version}, {"plain-control", plain}} {
			check(q.b)
			want, e := stockDatasetCatalog2161(q.b)
			if e != nil {
				t.Fatal(e)
			}
			for pair := 0; pair < 5; pair++ {
				for step := 0; step < 2; step++ {
					candidate := (pair+step)%2 != 0
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					start := time.Now()
					var got []datasetRef
					if candidate {
						got, e = datasetCatalog(q.b)
					} else {
						got, e = stockDatasetCatalog2161(q.b)
					}
					wall := time.Since(start)
					runtime.ReadMemStats(&m1)
					if e != nil || !reflect.DeepEqual(got, want) {
						t.Fatal("exact actual catalog", e)
					}
					t.Logf("actual %s %s pair=%d candidate=%t wrapped=%t refs=%d bytes=%d alloc=%d wall=%d", file, q.name, pair, candidate, datasetWrappedPrefix(q.b), len(got), len(q.b), m1.TotalAlloc-m0.TotalAlloc, wall.Nanoseconds())
				}
			}
		}
	}
}
