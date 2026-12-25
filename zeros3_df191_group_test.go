package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestDF191GroupLifecycle: a bucket whose history was made by transactions (DF188) is lost by one, collected (DF189's marks), and
// comes back into the serving store over a slow link, so as records that a client coded (DF190). Transactions go on beside it,
// but none gets into the closed scope or takes anything out of it. The bucket is then renamed by a transaction, its journal folded, its
// packs coded; it leaves again, and an import into a new store with the first one gone gives the same versions.
func TestDF191GroupLifecycle(t *testing.T) {
	useProductionLayout(t)
	df191Set(t, &nativeWireProbe, func(probe func()) time.Duration { probe(); return 0 }) // compress whenever it saves bytes, on a loaded machine too
	base := t.TempDir()
	dir := filepath.Join(base, "s")
	s := b4OpenMaint(t, dir)
	rng := rand.New(rand.NewPCG(191, 9))
	for _, b := range []string{"site", "other"} {
		mustOK(t, s.CreateBucket(b))
	}
	do := func(l ...TransactionChange) error {
		_, err := s.Transact(context.Background(), TransactionRequest{Do: l})
		return err
	}
	text := strings.Split(string(df158Text(rng, 1<<20)), "\n")
	page := func(i, v int) []byte { // much of a page is in others
		at := (i * 37) % (len(text) - 1200)
		return []byte(fmt.Sprintf("page %d, state %d\n%s", i, v, strings.Join(text[at:at+400+i%700], "\n")))
	}
	for v := range 3 {
		for i := range 60 {
			_, err := s.PutObject("site", fmt.Sprintf("live/%03d", i), page(i, v*b2i(i%3 == 0)), "text/html", nil)
			mustOK(t, err)
		}
		note := fmt.Sprint("release ", v)
		mustOK(t, do(TransactionChange{CopyPrefix: "s3://site/live/", To: "s3://site/release/", Replace: true}, TransactionChange{Put: "s3://site/current", Text: &note},
			TransactionChange{Put: "s3://other/note", Text: &note}))
	}
	mustOK(t, do(TransactionChange{Move: "s3://site/live/001", To: "s3://site/live/002"}, TransactionChange{Move: "s3://site/live/002", To: "s3://site/live/001"}))
	versions, others := df187Versions(t, s, "site"), df187Versions(t, s, "other")
	was, err := s.scopeNow("site", "")
	mustOK(t, err)

	p := df181Servers(t, s, s)
	file := filepath.Join(base, "site.tar")
	_, err = fetchArchive(p.cb, url.Values{"scope": {"s3://site"}, "compression": {"gzip"}}, file)
	mustOK(t, err)
	mustOK(t, do(TransactionChange{DeletePrefix: "s3://site/"}))
	zero := 0
	pr, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "site", KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&pr))
	s.sealSegments()
	for range 3 {
		_, err := s.maintainOnline(context.Background(), b4Opts())
		mustOK(t, err)
	}
	from := df191Files(t, file)

	defer func(n int) { scopeBatch = n }(scopeBatch)
	scopeBatch = 40
	groups, note := 0, "meanwhile"
	withTestHook(t, func(point string) {
		if point != hookScopeBatch {
			return
		}
		groups++
		for what, l := range map[string][]TransactionChange{
			"into":   {{Copy: "s3://other/note", To: "s3://site/zzz"}},
			"beside": {{Put: "s3://other/a", Text: &note}, {Put: "s3://site/current", Text: &note}},
			"below":  {{CopyPrefix: "s3://other/", To: "s3://site/other/"}},
		} {
			if err := do(l...); !errors.Is(err, errSlowDown) {
				t.Errorf("a transaction %s the closed scope: %v", what, err)
			}
		}
		if groups > 1 {
			if err := do(TransactionChange{DeletePrefix: "s3://site/"}); !errors.Is(err, errSlowDown) {
				t.Errorf("a transaction took the restored objects away: %v", err)
			}
		}
		if err := do(TransactionChange{Copy: "s3://other/note", To: fmt.Sprintf("s3://other/%d", groups)}); err != nil {
			t.Errorf("a transaction elsewhere: %v", err)
		}
	})
	res, err := restoreRoots(rootTransferConfig{Dest: p.cb, Workers: 4, WireMbit: 50}, from, nil)
	testHook = nil
	mustOK(t, err)
	if !res.Scopes[0].Exact || res.Scopes[0].State != was.state || groups < 3 || res.Wire >= res.Bytes*3/4 || res.Chunks == 0 {
		t.Fatalf("%+v after %d groups", res, groups)
	}
	if got := df187Versions(t, s, "site"); !slices.Equal(got, versions) {
		t.Fatal("other versions than before the loss")
	}
	if got := df187Versions(t, s, "other"); !slices.Equal(got, others) {
		t.Fatal("the neighbour's versions changed")
	}

	// It is a bucket like any other: moved as one, folded, collected, coded, opened again.
	mustOK(t, do(TransactionChange{MovePrefix: "s3://site/release/", To: "s3://site/old/"}))
	mustOK(t, do(TransactionChange{MovePrefix: "s3://site/old/", To: "s3://site/release/"}))
	moved, err := s.scopeNow("site", "")
	mustOK(t, err)
	if len(moved.rows) != len(was.rows)+2*60 {
		t.Fatalf("%d versions, %d before", len(moved.rows), len(was.rows))
	}
	mustOK(t, s.Close())
	_, err = sealJournalStoreFold(dir, true, true, 0)
	mustOK(t, err)
	before := dirBytes(t, filepath.Join(dir, "packs"))
	if s, err = OpenStore(dir); err != nil {
		t.Fatal(err)
	}
	s = df184GC(t, s)
	mustOK(t, s.Close())
	_, err = repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 50, Compress: true, RawMinBenefit: archiveMinBenefit})
	mustOK(t, err)
	if after := dirBytes(t, filepath.Join(dir, "packs")); after >= before*9/10 && os.Getenv("ZEROS3_G1_RETIRE_ALL") == "" {
		t.Fatalf("records that came coded stay as they came: %d bytes of packs, %d before", after, before)
	}
	last := filepath.Join(base, "last.tar")
	st, err := createArchive(dir, nil, nil, false, nil, []string{"s3://site"}, last, archGzip)
	mustOK(t, err)
	if st.Roots[0].State != moved.state {
		t.Fatal("fold, collection and coding changed the scope")
	}
	df158Verify(t, dir)
	mustOK(t, os.RemoveAll(dir))
	dst := filepath.Join(base, "dst")
	off, err := importArchiveFiles(dst, []string{last}, nil)
	mustOK(t, err)
	if !off.Scopes[0].Exact || off.Scopes[0].State != moved.state {
		t.Fatalf("%+v", off)
	}
	df158Verify(t, dst)
	d, err := OpenStore(dst)
	mustOK(t, err)
	defer d.Close()
	_, b, err := d.GetObject("site", "release/003")
	mustOK(t, err)
	if !bytes.Equal(b, page(3, 2)) {
		t.Fatal("other bytes")
	}
}
