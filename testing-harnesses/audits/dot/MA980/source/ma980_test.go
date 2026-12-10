package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMA980ShortSQLiteSigned(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	useLooseLayout(t, "checks the exact structural SQLite range route")
	for _, ps := range []int{1024, 4096} {
		t.Run(fmt.Sprint(ps), func(t *testing.T) {
			data, e := os.ReadFile(fmt.Sprintf("../data/audit-%d.db", ps))
			mustOK(t, e)
			s := repOpenStore(t, repModePrefer)
			_, e = s.PutObject("b", "sqlite", data, "application/x-sqlite3", nil)
			mustOK(t, e)
			ent, m := repManifestOf(t, s, "b", "sqlite")
			if !repHasRoot(s, ent.manifestUUID) {
				t.Fatal("no native SQLite")
			}
			cr := Credentials{AccessKeyID: "MA980_LOCAL", SecretAccessKey: "local-fixture-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(s, cr, "us-east-1"))
			defer srv.Close()
			d, e := s.repOpenReader(m, byteRange{0, int64(len(data) - 1)})
			mustOK(t, e)
			if d == nil || !bytes.Equal(repCollectReader(t, d), data) {
				t.Fatal("whole native proof")
			}
			for _, lane := range []struct{ off, n int }{
				{0, 100}, {ps*5 + 41, 157}, {ps*64 - 7, 315}, {ps * 32, 4096}, {ps*49 + 132, 16 << 10},
				{ps*60 + 19, (16 << 10) + 1}, {ps * 79, 64 << 10}, {len(data) - 411, 411},
			} {
				stamp := fmt.Sprintf("bytes %d-%d/%d", lane.off, lane.off+lane.n-1, len(data))
				hdr := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lane.off, lane.off+lane.n-1)}
				before := s.rep.rangeReads.Load()
				for range 2 {
					res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sqlite", nil, hdr)
					got, e := io.ReadAll(res.Body)
					res.Body.Close()
					mustOK(t, e)
					if res.StatusCode != 206 || res.Header.Get("Content-Range") != stamp || !bytes.Equal(got, data[lane.off:lane.off+lane.n]) {
						t.Fatal("signed range differs", lane, res.StatusCode)
					}
				}
				if s.rep.rangeReads.Load()-before != 2 {
					t.Fatal("did not use SQLite representation", lane)
				}
			}
		})
	}
}

func TestMA980WideSQLiteRoster(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	useLooseLayout(t, "native SQLite decoded roster control")
	data := repTestSQLite(4096, 512, 98041)
	s := repOpenStore(t, repModePrefer)
	_, e := s.PutObject("b", "wide", data, "application/x-sqlite3", nil)
	mustOK(t, e)
	_, m := repManifestOf(t, s, "b", "wide")
	for _, x := range []struct{ o, n int }{{0, 100}, {511, 1024}, {32765, 8192}, {1 << 20, 16384}, {len(data) - 100, 100}, {0, len(data)}} {
		r, e := s.repOpenReader(m, byteRange{int64(x.o), int64(x.o + x.n - 1)})
		mustOK(t, e)
		if r == nil || !bytes.Equal(repCollectReader(t, r), data[x.o:x.o+x.n]) {
			t.Fatal("wide native SQLite roster differs", x)
		}
	}
}
