package main

import (
	"fmt"
	"testing"
)

func TestLR184RealSource(t *testing.T) {
	rows, total, e := scanLocalFileForSync("zeros3.go")
	if e != nil || total <= 0 {
		t.Fatal(total, e)
	}
	desc := make([]syncChunkDescriptor, len(rows))
	for i, r := range rows {
		desc[i] = syncChunkDescriptor{SHA256: r.SHA256, Length: r.Length}
	}
	fmt.Printf("LR184_CORPUS native-engine-source %d %d\n", total, len(rows))
	lr184Check(t, "native-engine-source", desc)
}
