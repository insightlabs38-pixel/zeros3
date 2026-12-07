package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMA265RealSignedMetadataPublication(t *testing.T) {
	for _, bin := range []bool{false, true} {
		t.Run(fmt.Sprint(bin), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = bin
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			srv, signer := newTestServerAndSignerFor(t, s)
			ep := httptest.NewServer(srv)
			body := []byte(strings.Repeat("safe native fixture;", 30))
			payloads := map[string]string{
				"tight": strings.Repeat("o", 8<<10),
				"wide":  strings.Repeat("s", 72<<10),
				"wide2": strings.Repeat("w", 252<<10),
			}
			for k, meta := range payloads {
				resp := doSignedRequest(t, ep.Client(), ep.URL, signer, http.MethodPut, "/b/"+k, body, map[string]string{"X-Amz-Meta-Wide": meta})
				bs, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					t.Fatal(k, resp.StatusCode, string(bs))
				}
				ent, e := s.lookupObject("b", k)
				if e != nil {
					t.Fatal(e)
				}
				data, e := s.loadManifestBytes(ent.manifestUUID, ent.manifestSHA256)
				if e != nil || sha256.Sum256(data) != ent.manifestSHA256 {
					t.Fatal(k, e)
				}
				if bytes.HasPrefix(data, []byte(manifestBinMagic)) != bin {
					t.Fatal("wrong native encoding", bin, k)
				}
				_, packed := s.packLookup(ent.manifestSHA256)
				if packed != (k == "tight") {
					t.Fatal("wrong physical form", bin, k, len(data), packed)
				}
				var m manifestV1
				if e = unmarshalManifest(data, &m); e != nil || len(m.Metadata) != 1 || m.Metadata[0].Value != meta {
					t.Fatal("wrong native metadata", bin, k, e)
				}
			}
			ep.Close()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for k := range payloads {
				_, v, e := s.GetObject("b", k)
				if e != nil || !bytes.Equal(v, body) {
					t.Fatal("failed reopen", bin, k, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("failed deep verify", bin, e)
			}
		})
	}
}
