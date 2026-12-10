package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMA974ShortSQLiteSigned(t *testing.T) {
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
			cr := Credentials{AccessKeyID: "MA974_LOCAL", SecretAccessKey: "local-fixture-only"}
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

func TestMA974ProofBeforeVisible(t *testing.T) {
	message := errors.New("local measure proof did not finish")
	for _, n := range []int{1, 4096, 16 << 10} {
		for _, fail := range []bool{true, false} {
			b := bytes.Repeat([]byte{19}, n)
			rd := startRepStreamSized(&storeRepSource{}, func(w io.Writer) error {
				if _, e := w.Write(b[:n/2]); e != nil {
					return e
				}
				if _, e := w.Write(b[n/2:]); e != nil {
					return e
				}
				if fail {
					return message
				}
				return nil
			}, n+1)
			got, e := rd.next()
			rd.close()
			if fail {
				if len(got) != 0 || !errors.Is(e, message) {
					t.Fatal("unexpected bytes before producer finish", n, len(got), e)
				}
			} else if e != nil || !bytes.Equal(b, got) {
				t.Fatal("successful stream differed", n, e)
			}
		}
	}
}
