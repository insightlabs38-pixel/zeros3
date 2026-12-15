package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"runtime"
	"testing"
	"time"
)

func TestMA3453SignedBulkScratch(t *testing.T) {
	useLooseLayout(t, "measure bounded bulk transfer scratch on signed real paths")
	defer ma3453BoundScratch.Store(false)
	p := newBulkTestFixture(t)
	node := p.node(t)
	for _, shape := range []struct{ n, small, large int }{
		{1, 31, 0}, {8, 128, 0}, {64, 512, 0}, {8, 512, maxSyncChunkBytes}, {1, maxSyncChunkBytes, 0},
	} {
		var rows []syncChunkDescriptor
		var payload [][]byte
		batch := p.store.newCASBatch()
		for i := 0; i < shape.n; i++ {
			size := shape.small
			if i == shape.n-1 && shape.large > 0 {
				size = shape.large
			}
			body := genRandomBytes(int64(345300+shape.small+i), size)
			_, e := batch.Add(body)
			mustOK(t, e)
			rows = append(rows, bulkTestDesc(body))
			payload = append(payload, body)
		}
		mustOK(t, batch.Flush())
		wire := bulkTestFrame(payload...)
		for _, dir := range []string{"fetch", "upload"} {
			for r := 0; r < 5; r++ {
				for _, arm := range []int{r % 2, 1 - r%2} {
					ma3453BoundScratch.Store(arm != 0)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					st := time.Now()
					const transfers = 6
					for j := 0; j < transfers; j++ {
						if dir == "fetch" {
							n := 0
							mustOK(t, fetchBulkChunks(context.Background(), node.cfg, rows, func(i int, got []byte) error {
								if !bytes.Equal(got, payload[i]) {
									return fmt.Errorf("logical record %d differs", i)
								}
								n++
								return nil
							}, nil))
							if n != shape.n {
								t.Fatal("missing signed output")
							}
						} else {
							code, _ := rawBulkPost(t, node.cfg, zeros3BulkUploadPath, wire)
							if code != http.StatusOK {
								t.Fatalf("idempotent signed upload: %d", code)
							}
						}
					}
					ns := time.Since(st).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA3453 price flow=%s rows=%d payload=%d round=%d mode=%d transfers=%d ns=%d bytes=%d allocs=%d", dir, shape.n, bulkDescriptorBytes(rows), r, arm, transfers, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		}
	}
	t.Log("MA3453 exact: small, mixed and maximum signed transfers")
}

func TestMA3453BoundErrorPrecedence(t *testing.T) {
	defer ma3453BoundScratch.Store(false)
	for _, mode := range []bool{false, true} {
		ma3453BoundScratch.Store(mode)
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			node := bulkTestUploadServer(t, nil)
			body := genRandomBytes(345303, 256)
			frame := bulkTestFrame(body)
			binary.BigEndian.PutUint64(frame[12:20], 1)
			code, response := rawBulkPost(t, node.cfg, zeros3BulkUploadPath, frame)
			if code != http.StatusBadRequest || !bytes.Contains(response, []byte("records exceed the declared total")) {
				t.Fatalf("earlier bulk bound changed: %d %s", code, response)
			}
			if node.has(bulkTestDesc(body)) {
				t.Fatal("failed frame published payload")
			}
		})
	}
	ma3453BoundScratch.Store(true)
	t.Run("existing-validation", TestBulkFetch_ClientRejectsDishonestResponses)
	t.Run("upload-faults", TestBulkUpload_FailuresPublishNoPartialBatchAndNeverCommit)
	t.Log("MA3453 exact: aggregate bound, failure, verified prefix and no full publication")
}
