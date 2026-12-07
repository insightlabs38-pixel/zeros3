package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

func TestLR184OrderedRepeatDistance(t *testing.T) {
	const n = 8192
	pool := lr184Fixture(1024, "unique")
	for i := range pool {
		pool[i].Length = 32768
	}
	for _, width := range []int{64, 128, 256, 320, 344, 352, 356, 364, 384, 512, 1024} {
		rows := make([]syncChunkDescriptor, n)
		for i := range rows {
			rows[i] = pool[i%width]
		}
		d := lr184Metadata(rows)
		raw, e := json.Marshal(d)
		if e != nil {
			t.Fatal(e)
		}
		gz, e := lr184Gzip(raw)
		if e != nil {
			t.Fatal(e)
		}
		d.Chunks = []syncChunkDescriptor{}
		meta, e := json.Marshal(d)
		if e != nil {
			t.Fatal(e)
		}
		frame, e := lr184EncodeRows(rows, 2)
		if e != nil {
			t.Fatal(e)
		}
		encoded := lr184RawEnvelope(meta, frame)
		result, e := lr184FromRawEnvelope(encoded)
		if e != nil || !reflect.DeepEqual(result.Chunks, rows) {
			t.Fatal(width, e)
		}
		one, e := json.Marshal(rows[:1])
		if e != nil {
			t.Fatal(e)
		}
		fmt.Printf("LR184_DISTANCE %d %d %d %d %d\n", width, (len(one)-1)*width, len(raw), len(gz), len(encoded))
	}
}
