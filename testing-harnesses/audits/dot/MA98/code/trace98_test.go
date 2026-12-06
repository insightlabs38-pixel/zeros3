package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestMA98ObservedShapes(t *testing.T) {
	corpus := ma98Objects(t)
	for _, f := range corpus {
		ma98Var, ma98Skip, ma98List, ma98ListElements = [11]uint64{}, [13]uint64{}, [13]uint64{}, [13]uint64{}
		r := bytes.NewReader(f.data)
		_, e := repPQOpen(r, int64(len(f.data)), repPQLimits{Hard: true})
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("actual footer %s varints=%v skipped=%v list_headers=%v list_elements=%v", filepath.Base(f.path), ma98Var, ma98Skip, ma98List, ma98ListElements)
		ma98Var, ma98Skip, ma98List, ma98ListElements = [11]uint64{}, [13]uint64{}, [13]uint64{}, [13]uint64{}
		for _, p := range f.headers {
			if _, e := repPQParsePageHeader(p, repPQLimits{}); e != nil {
				t.Fatal(e)
			}
		}
		t.Logf("actual pages %s varints=%v skipped=%v list_headers=%v list_elements=%v", filepath.Base(f.path), ma98Var, ma98Skip, ma98List, ma98ListElements)
	}
}
