//go:build linux

package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestMA1839PlainCarryAuthentic(t *testing.T) {
	g1CDCSpecific(t, "layout")
	raw, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(raw) < 1<<20 {
		t.Fatal("missing source fixture")
	}
	objs := map[string][]byte{}
	for i := range 96 {
		off := i * 98171 % (len(raw) - (96 << 10))
		name := fmt.Sprintf("t%03d", i)
		objs[name] = bytes.Clone(raw[off : off+(96<<10)])
	}
	dir := df47Warm(t, objs)
	before := df47Payloads(t, dir, packCodecDeflate)
	df47Shrink(t, dir, objs, func(k string) bool { return k[len(k)-1] == '3' || k[len(k)-1] == '7' })
	out, e := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true})
	mustOK(t, e)
	after := df47Payloads(t, dir, packCodecDeflate)
	if len(after) < 32 || out.PlainTransported < 32 || out.PacksDeleted == 0 {
		t.Fatal("did not use actual physical DEFLATE transport", len(after), out.PlainTransported)
	}
	for sum, b := range after {
		if !bytes.Equal(b, before[sum]) {
			t.Fatal("transport recoded a surviving record")
		}
	}
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	h, sig := newTestServerAndSignerFor(t, s)
	for _, key := range []string{"t000", "t040", "t092"} {
		uri := "/b/" + key
		q := httptest.NewRequest(http.MethodGet, uri, nil)
		q.Header.Set("Range", "bytes=4096-8191")
		signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), objs[key][4096:8192]) {
			t.Fatal("signed range differed", key, w.Code)
		}
	}
	t.Logf("MA1839 transported=%d deflate=%d copied=%d written=%d signed=3", out.PlainTransported, len(after), out.RecordsCopied, out.BytesWritten)
}
