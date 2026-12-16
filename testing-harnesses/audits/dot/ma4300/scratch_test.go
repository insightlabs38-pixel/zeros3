package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

type ma4300Writer struct {
	*httptest.ResponseRecorder
	before func()
}

func (w *ma4300Writer) Write(p []byte) (int, error) {
	if w.before != nil {
		w.before()
		w.before = nil
	}
	return w.ResponseRecorder.Write(p)
}

func TestMA4300SignedScratch(t *testing.T) {
	useProductionLayout(t)
	e := p2New(t)
	p := bytes.Repeat([]byte("same packed small data; distinct manifest identity.\n"), 61)
	put := func(k string) { _, err := e.s.PutObject("b", k, p, "text/plain", nil); mustOK(t, err) }
	for i := range 544 {
		put(fmt.Sprintf("dense/k-%03d", i))
	}
	e.s.sealSegments()
	for j := range 12 {
		for i := range 18 {
			put(fmt.Sprintf("spread/k-%03d-%02d", i, j))
		}
		if j < 5 {
			put(fmt.Sprintf("fold/g-%02d/δ", j))
		}
		e.s.sealSegments()
	}
	packs := len(e.s.packSnap().packs)
	if packs <= packHandleSlots {
		t.Fatal("expected actual interleaved segment placement", packs)
	}
	noRefs := func() {
		c := &e.s.fds
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, d := range c.m {
			if d.refs != 0 {
				t.Error("manifest FD lived beyond assembly", d.refs)
			}
		}
	}
	checks := 0
	for _, query := range []string{"list-type=2&prefix=dense%2F&max-keys=512",
		"list-type=2&prefix=spread%2F&max-keys=128", "list-type=2&prefix=dense%2F&max-keys=4",
		"list-type=2&prefix=fold%2F&delimiter=%2F&encoding-type=url", "list-type=2&prefix=unmatched"} {
		stock := httptest.NewRecorder()
		e.srv.ma4300StockList(stock, "b", query)
		w := ma4300Writer{ResponseRecorder: httptest.NewRecorder(), before: noRefs}
		r := mustSignedRequest(t, e.signer, http.MethodGet, "http://test.invalid/b?"+query, nil)
		r.RequestURI = r.URL.RequestURI()
		e.srv.ServeHTTP(&w, r)
		if w.Code != 200 || w.before != nil || w.Code != stock.Code || !bytes.Equal(w.Body.Bytes(), stock.Body.Bytes()) {
			t.Fatal("signed LIST differed from stock", query, w.Code, stock.Code)
		}
		checks++
	}
	if st := e.s.mcache.stats(); st.Entries != 0 || st.Loads != 0 {
		t.Fatal("LIST filled serving cache", st)
	}
	page, err := e.s.ListObjectsV2("b", "dense/", "", "", 1)
	mustOK(t, err)
	if len(page.contents) != 1 {
		t.Fatal("missing dense positive control")
	}
	entry := page.contents[0].entry
	want, err := e.s.ma4300StockCreatedAt(entry, &packHandles{fds: &e.s.fds})
	mustOK(t, err)
	normal := &packHandles{fds: &e.s.fds, scratch: true}
	at, err := e.s.manifestCreatedAt(entry, normal)
	mustOK(t, err)
	if !at.Equal(want) || cap(normal.buf) == 0 || len(normal.held) != 0 {
		t.Fatal("normal scratch was not reused or leaked descriptor", cap(normal.buf), len(normal.held))
	}
	normal.buf, normal.out = make([]byte, 0, 512<<10), make([]byte, 0, 512<<10)
	at, err = e.s.manifestCreatedAt(entry, normal)
	mustOK(t, err)
	if !at.Equal(want) || normal.buf != nil || normal.out != nil || len(normal.held) != 0 {
		t.Fatal("oversized scratch survived verified lookup")
	}
	noRefs()
	t.Logf("MA4300 exact signed pages=%d packs=%d bounded scratch and descriptor close", checks, packs)
}
