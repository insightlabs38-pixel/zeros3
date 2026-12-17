package main

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"syscall"
	"testing"
)

func buildMA5004(t *testing.T) (string, map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	was := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = was }()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 96 {
		k := fmt.Sprintf("merge-%04d", i)
		buf := df72Text(i+23500, 12<<10)
		_, e = s.PutObject("b", k, buf, "application/octet-stream", nil)
		mustOK(t, e)
		want[k] = buf
	}
	mustOK(t, s.Close())
	opt := defaultCompactOptions()
	opt.TargetBytes, opt.MinBytes, opt.Compress = 2<<10, 1, true
	_, e = compactStore(dir, opt)
	mustOK(t, e)
	return dir, want
}
func inventoryMA5004(t *testing.T, s *Store) ([]string, int64) {
	t.Helper()
	var ids []string
	var disk int64
	st := s.packSnap()
	for i, p := range st.packs {
		if p.open || st.isGone(uint32(i)) {
			continue
		}
		fi, e := os.Stat(p.path)
		mustOK(t, e)
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			t.Fatal("missing ext4 allocation receipt")
		}
		disk += st.Blocks * 512
		ids = append(ids, p.id)
	}
	slices.Sort(ids)
	return ids, disk
}
func TestMA5004TinyOptionalGroupCap(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, capn := range []int{1, 8} {
		t.Run(fmt.Sprintf("limit-%d", capn), func(t *testing.T) {
			dir, want := buildMA5004(t)
			s := b4OpenMaint(t, dir)
			r, e := s.computeReachabilityObserved(false, nil)
			mustOK(t, e)
			us := s.packUsages(r.live())
			if len(us) < 12 {
				t.Fatalf("insufficient actual compressed packs: %d", len(us))
			}
			for _, u := range us {
				if u.rawCandidate() || u.partiallyDead() || u.fullyDead() || u.Size >= archiveConsolidateBelow {
					t.Fatalf("competing candidacy %+v", u)
				}
			}
			in, initialBytes := inventoryMA5004(t, s)
			opt := df72TestOpts()
			opt.MaxSourcePacks = capn
			prev, oldBytes := in, initialBytes
			attempted := 0
			for step := range 3 {
				mr := df85Pass(t, s, opt)
				got, alloc := inventoryMA5004(t, s)
				if mr.SmallMerged > 0 {
					attempted++
				}
				t.Logf("MA5004 limit=%d epoch=%d candidates=%d merged_selected=%d deferred=%d writes=%d writer_bytes=%d retired=%d packs=%d->%d allocated=%d->%d identical_ids=%v", capn, step, mr.CandidatePacks, mr.SmallMerged, mr.PacksDeferred, mr.PacksWritten, mr.BytesWritten, mr.PacksRetired, len(prev), len(got), oldBytes, alloc, slices.Equal(prev, got))
				if capn == 1 && len(got) < len(prev) {
					t.Fatalf("one source unexpectedly lowered file count: report=%+v", mr)
				}
				prev, oldBytes = got, alloc
			}
			if attempted == 0 {
				t.Fatal("did not enter optional small-merge policy")
			}
			if capn == 8 && len(prev) >= len(in) {
				t.Fatal("roomy physical merge did not lower file count")
			}
			b4Check(t, s, want)
			mustOK(t, s.Close())
			reopened, err := OpenStore(dir)
			mustOK(t, err)
			defer reopened.Close()
			server, signer := newTestServerAndSignerFor(t, reopened)
			ts := httptest.NewServer(server)
			defer ts.Close()
			for _, k := range slices.Sorted(maps.Keys(want)) {
				resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+k, nil, nil)
				body, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				mustOK(t, e)
				if resp.StatusCode != http.StatusOK || !bytes.Equal(body, want[k]) {
					t.Fatalf("signed reopened GET %s differs", k)
				}
			}
			verify, err := reopened.Verify(true)
			mustOK(t, err)
			if !verify.OK() {
				t.Fatalf("deep reopened verification: %+v", verify.Issues)
			}
		})
	}
}
