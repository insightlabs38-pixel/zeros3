package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

const runs = 256

var sink int

func marshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func fixture(run, width int, mode string, shared []string) nsBatchReply {
	p := nsBatchReply{Version: 3, Epoch: "0123456789abcdef0123456789abcdef", Items: make([]nsBatchOutcome, width)}
	var sharedError []byte
	if mode == "shared-errors" {
		sharedError = marshal(syncErrorBody{Code: "NoSuchSnapshot", Message: "the named snapshot is unavailable; exact shared reply fixture"})
	}
	for i := range p.Items {
		var id string
		if shared != nil {
			id = shared[i]
		} else {
			id = fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", run, i, 0, 0, i*31)
		}
		x := nsBatchOutcome{Stage: "done", VersionID: id, Size: int64(4096 + i), Chunks: 1}
		switch {
		case mode == "shared-errors":
			x = nsBatchOutcome{Stage: "snapshot", Status: 404, Body: sharedError}
		case mode == "unchanged":
			x.Unchanged = true
		case mode == "sparse" && i%32 != 0:
			x = nsBatchOutcome{Stage: "skip"}
		case mode == "errors" || mode == "mixed" && i%19 == 0:
			x = nsBatchOutcome{Stage: "source", Status: 404, Body: marshal(syncErrorBody{Code: "NoSuchKey", Message: fmt.Sprintf("fixture %d <key>& \"雪\" \\ %s", i, strings.Repeat("x", i%47))})}
		}
		p.Items[i] = x
	}
	return p
}

func measurement(width int, mode string, serial bool) (int64, uint64, int64, uint64) {
	externallyOwned := make([]string, width)
	for i := range externallyOwned {
		externallyOwned[i] = fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", 17, i, 0, 0, i*31)
	}
	runtime.GC()
	var before, held, replay runtime.MemStats
	runtime.ReadMemStats(&before)
	a, b := make([]nsBatchReply, 0, runs), make([][]byte, 0, runs)
	for r := range runs {
		p := fixture(r, width, mode, externallyOwned)
		wire := marshal(p) // both server arms encode the initial reply at the same point
		sink += len(wire)
		if serial {
			b = append(b, wire)
		} else {
			a = append(a, p)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&held)
	start := time.Now()
	for r := range runs {
		if serial {
			sink += len(b[r])
		} else {
			sink += len(marshal(a[r]))
		}
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&replay)
	runtime.KeepAlive(externallyOwned)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	return int64(held.HeapAlloc) - int64(before.HeapAlloc), held.TotalAlloc - before.TotalAlloc, elapsed.Nanoseconds(), replay.TotalAlloc - held.TotalAlloc
}

func main() {
	fmt.Printf("MA4704 outcome_bytes=%d reply_bytes=%d\n", unsafe.Sizeof(nsBatchOutcome{}), unsafe.Sizeof(nsBatchReply{}))
	for _, s := range []struct {
		width int
		mode  string
	}{{512, "done"}, {512, "unchanged"}, {512, "sparse"}, {512, "mixed"}, {512, "errors"}, {512, "shared-errors"}, {32, "done"}, {1, "mixed"}} {
		for r := range 3 {
			p := fixture(r, s.width, s.mode, nil)
			original := marshal(p)
			var copied nsBatchReply
			if err := json.Unmarshal(original, &copied); err != nil || !bytes.Equal(original, marshal(copied)) {
				panic("wire mismatch")
			}
			for offset := range 3 {
				arm := (offset + r) % 3
				h, a, n, z := measurement(s.width, s.mode, arm == 1)
				fmt.Printf("MA4704 width=%d mode=%s round=%d arm=%d retained=%d setup_alloc=%d replay_ns=%d replay_alloc=%d wire=%d\n", s.width, s.mode, r, arm, h, a, n, z, len(original))
			}
		}
	}
	if sink == 0 {
		panic("missing replay")
	}
}
