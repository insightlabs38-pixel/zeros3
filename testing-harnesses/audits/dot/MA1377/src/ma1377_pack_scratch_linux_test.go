package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMA1377DeflateV1V2(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, v := range []int{1, 2} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			t.Setenv("ZEROS3_PACK_FORMAT", fmt.Sprint(v))
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 384 {
				k := fmt.Sprintf("k/%06d", i)
				_, e = s.PutObject("b", k, df72Text(i, 1024), "text/plain", map[string]string{"note": strings.Repeat("bounded test fixture ", 40)})
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			r := b5Repack(t, root, repackOptions{TargetBytes: 2 << 20, BlockLog: 12})
			if r.PacksWritten == 0 {
				t.Fatal("no actual repack")
			}
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			page, e := s.ListObjectsV2("b", "", "", "", 1000)
			mustOK(t, e)
			if !s.listManifestScratchUseful(page) {
				t.Fatal("ordinary deflate eligibility false")
			}
			st := s.packSnap()
			h := &packHandles{fds: &s.fds}
			defer h.close()
			scratch := make([]byte, 4096)
			for _, row := range page.contents {
				sum := row.entry.manifestSHA256
				loc, ok := st.lookup(sum)
				if !ok || loc.codec != packCodecDeflate || st.packs[loc.pack].v2 != (v == 2) {
					t.Fatal("fixture does not exercise real deflate for this pack format", v, loc, ok)
				}
				w, e := st.readPackedRecord(sum, loc, h, s.packTrace, false)
				mustOK(t, e)
				d, e := st.readPackedRecordBuffers(sum, loc, h, s.packTrace, false, scratch[:2048:2048], scratch[2048:])
				mustOK(t, e)
				if !bytes.Equal(w, d) || len(d) == 0 || &d[0] != &scratch[2048] {
					t.Fatal("scratch did not decode the same bytes in place")
				}
				tm, e := s.manifestCreatedAt(row.entry, h)
				mustOK(t, e)
				got, e := s.manifestCreatedAtScratch(row.entry, h, scratch)
				mustOK(t, e)
				if !got.Equal(tm) {
					t.Fatal("date changed")
				}
			}
			verify, e := s.Verify(true)
			mustOK(t, e)
			if !verify.OK() {
				t.Fatal("reopen verification")
			}
			creds := Credentials{AccessKeyID: "AKIAMA1377LOCAL001", SecretAccessKey: "MA1377LocalFixtureOnly00000000000"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer server.Close()
			resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)
			b, e := io.ReadAll(resp.Body)
			mustOK(t, e)
			mustOK(t, resp.Body.Close())
			if resp.StatusCode != 200 || !bytes.Contains(b, []byte("<KeyCount>384</KeyCount>")) {
				t.Fatal("signed LIST mismatch", resp.StatusCode)
			}
			t.Logf("MA1377 v=%d exact_deflate=%d", v, len(page.contents))
		})
	}
}
