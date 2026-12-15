package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"testing"
)

func TestMA3463SignedBounds(t *testing.T) {
	useLooseLayout(t, "signed tiny and large aggregate scratch controls")
	p := newBulkTestFixture(t)
	node := p.node(t)
	for _, size := range []int{31, 512, maxSyncChunkBytes} {
		body := genRandomBytes(int64(346300+size), size)
		wire := bulkTestFrame(body)
		code, _ := rawBulkPost(t, node.cfg, zeros3BulkUploadPath, wire)
		if code != http.StatusOK {
			t.Fatalf("signed input size=%d: %d", size, code)
		}
		var keep bytes.Buffer
		want := []syncChunkDescriptor{bulkTestDesc(body)}
		seen := 0
		mustOK(t, fetchBulkChunks(context.Background(), node.cfg, want, func(i int, b []byte) error {
			if i != 0 || !bytes.Equal(b, body) {
				return fmt.Errorf("wrong verified logical payload")
			}
			seen++
			return nil
		}, &keep))
		if seen != 1 || !bytes.Equal(wire, keep.Bytes()) {
			t.Fatal("logical or frame bytes changed")
		}
	}
	t.Log("MA3463 exact: real tiny and maximum signed upload/fetch frames")
}
func TestMA3463AggregateError(t *testing.T) {
	node := bulkTestUploadServer(t, nil)
	body := genRandomBytes(346301, 256)
	frame := bulkTestFrame(body)
	binary.BigEndian.PutUint64(frame[12:20], 1)
	code, response := rawBulkPost(t, node.cfg, zeros3BulkUploadPath, frame)
	if code != http.StatusBadRequest || !bytes.Contains(response, []byte("records exceed the declared total")) {
		t.Fatalf("body exceeded the aggregate before the original refusal: %d %s", code, response)
	}
	if node.has(bulkTestDesc(body)) {
		t.Fatal("failed frame published payload")
	}
	t.Log("MA3463 exact: aggregate rejection precedes slicing and leaves content unpublished")
}
