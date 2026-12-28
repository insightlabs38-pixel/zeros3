package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestBacklogJ1MultipartFeatures2712(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	old, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-df70-source/zeros3.go")
	must(e)
	linked, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/link")
	must(e)
	first := append(append(bytes.Clone(src), old...), linked...)
	replacement := append(append(bytes.Clone(linked), src...), old...)
	final := src[:32768]
	for _, profile := range []string{"j1", "j2"} {
		t.Run(profile, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			t.Setenv("ZEROS3_JOURNAL_FORMAT", profile)
			research := storeResearch{multipartPages: true, multipartAdopt: true}
			root := t.TempDir()
			s, e := openStoreWithFeatures(root, true, nsCheckpointDefault(), false, false, false, research)
			must(e)
			if (s.journal.group != nil) != (profile == "j2") {
				t.Fatal("actual journal profile")
			}
			f := s.formatSnapshot()
			if slices.Contains(f.Features, multipartJ1Feature) != (profile == "j1") || !slices.Contains(f.Features, journalPartPagesFeature) || !slices.Contains(f.Features, multipartAdoptFeature) {
				t.Fatal("actual feature boundary", f.Features)
			}
			must(s.CreateBucket("fixture"))
			must(s.Close())
			// The actual previous DF235 reader knows original gated features but
			// must refuse the new J1-specific marker before a new multipart frame.
			if profile == "j1" {
				oldBin := "/workspace/scratch/59970b1bf780/zs-old-df235-2659"
				out, e := exec.Command(oldBin, "verify", "-store", root, "-json").CombinedOutput()
				if e == nil || !strings.Contains(string(out), multipartJ1Feature) {
					t.Fatal("actual predecessor refusal", e, string(out))
				}
			}
			s, e = openStoreWithFeatures(root, true, nsCheckpointDefault(), false, false, false, research)
			must(e)
			id, e := s.CreateMultipartUpload("fixture", "multipart", "application/octet-stream", nil)
			must(e)
			abortID, e := s.CreateMultipartUpload("fixture", "aborted", "application/octet-stream", nil)
			must(e)
			cred := Credentials{AccessKeyID: "LOCAL2712", SecretAccessKey: "OwnedMultipartJ1Fixture"}
			srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
			cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
			part := func(key, id string, num int, data []byte) string {
				path := syncObjectPath("fixture", key) + "?partNumber=" + fmt.Sprint(num) + "&uploadId=" + url.QueryEscape(id)
				r, b, e := cfg.signAndDo(t.Context(), http.MethodPut, path, data, nil)
				must(e)
				if r.StatusCode != 200 {
					t.Fatal("actual part", num, r.StatusCode, string(b))
				}
				return strings.Trim(r.Header.Get("ETag"), "\"")
			}
			oldETag := part("multipart", id, 1, first)
			rows, e := s.ListParts("fixture", "multipart", id)
			must(e)
			if len(rows) != 1 || rows[0].pages == "" || len(rows[0].chunks) < journalPartPageMin || rows[0].proof == nil {
				t.Fatal("actual native pages/frontier first", len(rows))
			}
			etag := part("multipart", id, 1, replacement)
			if etag == oldETag {
				t.Fatal("actual replacement ETag")
			}
			etag2 := part("multipart", id, 2, final)
			_ = part("aborted", abortID, 1, final)
			must(s.AbortMultipartUpload("fixture", "aborted", abortID))
			srv.Close()
			must(s.Close())
			// Read-only pending upload recovery before completion, with page refs
			// and SHA evidence decoded under the exact existing feature boundary.
			ro, e := OpenStoreShared(root)
			must(e)
			rows, e = ro.ListParts("fixture", "multipart", id)
			must(e)
			if len(rows) != 2 || rows[0].etag != etag || rows[1].etag != etag2 || rows[0].pages == "" || rows[0].proof == nil || rows[1].proof == nil {
				t.Fatal("actual reopened pending parts")
			}
			chunks := len(rows[0].chunks)
			partSHA := sha256.Sum256(replacement)
			if rows[0].proof.Part != hex.EncodeToString(partSHA[:]) {
				t.Fatal("actual part proof mismatch")
			}
			if _, e = ro.ListParts("fixture", "aborted", abortID); e == nil {
				t.Fatal("actual aborted root persisted")
			}
			must(ro.Close())
			if profile == "j1" {
				_, e = sealJournalStoreFold(root, false, false, 1)
				must(e)
			}
			s, e = openStoreWithFeatures(root, true, nsCheckpointDefault(), false, false, false, research)
			must(e)
			rows, e = s.ListParts("fixture", "multipart", id)
			must(e)
			if len(rows) != 2 || rows[0].pages == "" || len(rows[0].chunks) != chunks {
				t.Fatal("actual sealed/reopened pending refs")
			}
			_, _, e = s.CompleteMultipartUpload("fixture", "multipart", id, []completedPart{{PartNumber: 1, ETag: etag}, {PartNumber: 2, ETag: etag2}})
			must(e)
			want := append(bytes.Clone(replacement), final...)
			_, body, e := s.GetObject("fixture", "multipart")
			must(e)
			if !bytes.Equal(body, want) {
				t.Fatal("exact native completion")
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			must(s.Close())
			ro, e = OpenStoreShared(root)
			must(e)
			defer ro.Close()
			_, body, e = ro.GetObject("fixture", "multipart")
			must(e)
			if !bytes.Equal(body, want) {
				t.Fatal("reopened native completion")
			}
			v, e = ro.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual %s multipart feature: native page rows=%d replaced part=%d bytes final=%d full current/reopened/deep exact", profile, chunks, len(replacement), len(final))
		})
	}
}
