package resume

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A complete local proof vector for immutable physical bytes is provided by
// the test, not fetched from the range endpoint. A production reader could
// not assume that a cached page is covered by one of its existing proofs.
func readProof81(client *http.Client, url string, size, off, n int, proof [][32]byte, expected [32]byte) (int, error) {
	if n <= 0 || off < 0 || off > size || n > size-off || len(proof) != (n-1)/page81+1 {
		return 0, fmt.Errorf("fixture proof geometry mismatch")
	}
	out := make([]byte, n)
	done, saved := 0, 0
	for attempt := 0; attempt < 4; attempt++ {
		readStart := off + done
		req, e := http.NewRequest(http.MethodGet, url, nil)
		if e != nil {
			return saved, e
		}
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", readStart, off+n-1))
		resp, e := client.Do(req)
		if e != nil {
			return saved, e
		}
		if resp.StatusCode != http.StatusPartialContent || resp.ContentLength != int64(n-done) ||
			resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", readStart, off+n-1, size) {
			resp.Body.Close()
			return saved, fmt.Errorf("reply range not confirmed")
		}
		saved += done
		for done < n {
			next := min(n, done+page81)
			if _, e = io.ReadFull(resp.Body, out[done:next]); e != nil {
				break
			}
			if sha256.Sum256(out[done:next]) != proof[done/page81] {
				resp.Body.Close()
				return saved, fmt.Errorf("local proof did not match the published page")
			}
			done = next
		}
		resp.Body.Close()
		if done == n {
			if sha256.Sum256(out) != expected {
				return saved, fmt.Errorf("application digest mismatch")
			}
			return saved, nil
		}
		if e != io.EOF && e != io.ErrUnexpectedEOF {
			return saved, e
		}
	}
	return saved, fmt.Errorf("retry limit")
}
func TestLR81IndependentProof(t *testing.T) {
	data := make([]byte, 8<<20+8192)
	for i := range data {
		data[i] = byte((i*17 + i/531) % 251)
	}
	off := 8192
	for _, n := range []int{128 << 10, 2 << 20, 8 << 20, (2 << 20) - 31} {
		proof := [][32]byte{}
		for at := 0; at < n; at += page81 {
			proof = append(proof, sha256.Sum256(data[off+at:off+min(n, at+page81)]))
		}
		for _, v := range []string{"weak", "missing", "changed", "unconfirmed", "new-bytes"} {
			o := &origin81{payload: data, variant: v, cuts: []int{3 * n / 4}}
			s := httptest.NewServer(o)
			saved, e := readProof81(s.Client(), s.URL+"/pack", len(data), off, n, proof, sha256.Sum256(data[off:off+n]))
			s.Close()
			if (e != nil) != (v == "new-bytes") {
				t.Fatal(n, v, e)
			}
			if e == nil && int64(n+3*n/4-saved) != o.wire.Load() {
				t.Fatal("wire bytes did not match resumed geometry", n, v, saved, o.wire.Load())
			}
			fmt.Printf("PROOF81\t%d\t%s\t%d\t%d\t%d\t%d\t%t\n", n, v, 32*len(proof), o.calls.Load(), o.wire.Load(), saved, e == nil)
		}
	}
}
