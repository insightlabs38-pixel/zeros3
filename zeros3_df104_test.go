package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

// df104LowDebtFloor makes the byte-debt trigger (DF104) fire after a few KiB of journal.
func df104LowDebtFloor(t *testing.T, floor int64) {
	old := nsDebtFloor
	nsDebtFloor = floor
	t.Cleanup(func() { nsDebtFloor = old })
}

// df104Churn writes n PUTs over keys k/0..k/(keys-1) with a keep-last-1 prune every pruneEvery PUTs (0:
// none) and an upload, part and abort every 50 PUTs: the namespace stays small while the journal grows.
func df104Churn(t *testing.T, s *Store, from, n, keys, pruneEvery int) {
	t.Helper()
	for i := from; i < from+n; i++ {
		_, err := s.PutObject("b", fmt.Sprintf("k/%d", i%keys), []byte(fmt.Sprintf("v%d", i)), "text/plain", nil)
		mustOK(t, err)
		if pruneEvery > 0 && (i+1)%pruneEvery == 0 {
			res := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
			mustOK(t, s.ApplyHistoryPrune(&res))
		}
		if i%50 == 49 {
			id, err := s.CreateMultipartUpload("b", fmt.Sprintf("m/%d", i), "text/plain", nil)
			mustOK(t, err)
			_, err = s.UploadPart("b", fmt.Sprintf("m/%d", i), id, 1, []byte("part"))
			mustOK(t, err)
			if i%100 == 99 {
				mustOK(t, s.AbortMultipartUpload("b", fmt.Sprintf("m/%d", i), id))
			}
		}
	}
}

// df104Published is the checkpoint the open publishes or adopted: its covered offset and file size.
func df104Published(s *Store) (int64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ns.pubEnd, s.ns.pubBytes
}

// TestDF104DebtCheckpoint: journal written behind a small namespace (pruned versions, a hot key, aborted
// uploads) publishes a checkpoint once the suffix reaches the floor and the checkpoint's size, so the
// suffix an open replays stays bounded; the reopened namespace equals an independent full replay.
func TestDF104DebtCheckpoint(t *testing.T) {
	t.Run("bounded suffix", func(t *testing.T) {
		df104LowDebtFloor(t, 8<<10)
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		published := 0
		var last int64
		for round := 0; round < 6; round++ {
			df104Churn(t, s, round*150, 150, 3, 20)
			s.ns.wg.Wait()
			end, size := df104Published(s)
			if end > last {
				published++
				last = end
			}
			// The trigger runs at each namespace change; once quiet, the suffix is below the bound plus the
			// frames written after the last change that could fire it.
			if suffix := s.journal.end.Load() - end; suffix >= max(nsDebtFloor, size)+4<<10 {
				t.Fatalf("round %d: suffix %d bytes, checkpoint %d bytes", round, suffix, size)
			}
		}
		t.Logf("%d checkpoints published over %d journal bytes", published, s.journal.end.Load())
		if published < 3 {
			t.Fatalf("%d checkpoints published", published)
		}
		if g := s.ns.gen; g == nil || !g.meta.Published || g.meta.Offset != last {
			t.Fatal("the recorded checkpoint is not the published generation")
		}
		want := nsDump(t, s)
		mustOK(t, s.Close())
		assertCheckpointState(t, dir)
		if got := nsDump(t, checkpointTestOpen(t, dir, true)); got != want {
			t.Fatal("reopened namespace differs from the live one")
		}
		o, err := OpenStore(dir)
		mustOK(t, err)
		defer o.Close()
		if end, size := df104Published(o); end != last || size <= 0 {
			t.Fatalf("adoption recorded %d/%d, want offset %d", end, size, last)
		}
		v, err := o.Verify(true)
		if err != nil || !v.OK() {
			t.Fatalf("verify: %v %+v", err, v.Issues)
		}
	})
	t.Run("large checkpoint waits", func(t *testing.T) {
		// Every version retained: the checkpoint grows with the journal, and a new one is published only
		// after as many journal bytes as the last one holds, so checkpoint bytes stay about one per journal byte.
		df104LowDebtFloor(t, 4<<10)
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		var written int64
		var mu sync.Mutex
		testHook = func(point string) {
			if point == hookNamespaceSwapped {
				s.mu.Lock()
				size := s.ns.pubBytes
				s.mu.Unlock()
				mu.Lock()
				written += size
				mu.Unlock()
			}
		}
		t.Cleanup(func() { testHook = nil })
		df104Churn(t, s, 0, 1500, 40, 0)
		s.ns.wg.Wait()
		end, size := df104Published(s)
		if end == 0 || size == 0 {
			t.Fatal("nothing published")
		}
		mu.Lock()
		amp := float64(written) / float64(s.journal.end.Load())
		mu.Unlock()
		t.Logf("checkpoint bytes per journal byte %.2f (%d / %d)", amp, written, s.journal.end.Load())
		if amp > 2 {
			t.Fatalf("checkpoint bytes %d for %d journal bytes", written, s.journal.end.Load())
		}
		want := nsDump(t, s)
		mustOK(t, s.Close())
		testHook = nil
		assertCheckpointState(t, dir)
		if got := nsDump(t, checkpointTestOpen(t, dir, true)); got != want {
			t.Fatal("reopened namespace differs from the live one")
		}
	})
	t.Run("checkpoints off", func(t *testing.T) {
		df104LowDebtFloor(t, 4<<10)
		dir := t.TempDir()
		s, err := openStore(dir, true, false)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		df104Churn(t, s, 0, 300, 2, 20)
		s.ns.wg.Wait()
		mustOK(t, s.Close())
		if _, err := os.Stat(filepath.Join(dir, "journal", nsGenName)); !os.IsNotExist(err) {
			t.Fatalf("an open without checkpoint publication published one: %v", err)
		}
	})
	t.Run("concurrent writes", func(t *testing.T) {
		df104LowDebtFloor(t, 4<<10)
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		var wg sync.WaitGroup
		for w := 0; w < 4; w++ {
			wg.Go(func() {
				for i := 0; i < 200; i++ {
					if _, err := s.PutObject("b", fmt.Sprintf("w%d/%d", w, i%3), []byte(strconv.Itoa(i)), "text/plain", nil); err != nil {
						t.Error(err)
						return
					}
					if i%40 == 39 {
						if err := s.DeleteObject("b", fmt.Sprintf("w%d/%d", w, i%3)); err != nil {
							t.Error(err)
							return
						}
					}
				}
			})
		}
		wg.Wait()
		s.ns.wg.Wait()
		if end, _ := df104Published(s); end == 0 {
			t.Fatal("nothing published")
		}
		want := nsDump(t, s)
		mustOK(t, s.Close())
		assertCheckpointState(t, dir)
		if got := nsDump(t, checkpointTestOpen(t, dir, true)); got != want {
			t.Fatal("reopened namespace differs from the live one")
		}
	})
}

// TestDF104DebtCheckpointCuts: a process killed anywhere in a debt-triggered publication reopens, from the
// checkpoint and by full replay alike, to the same namespace, which holds every acknowledged PUT.
func TestDF104DebtCheckpointCuts(t *testing.T) {
	if dir := os.Getenv("ZEROS3_TEST_DF104_CHILD"); dir != "" {
		nsDebtFloor = 4 << 10
		cut := os.Getenv("ZEROS3_TEST_DF104_CUT")
		s, err := OpenStore(dir)
		if err != nil {
			os.Exit(95)
		}
		acked := filepath.Join(dir, "acked")
		testHook = func(point string) {
			if point == cut {
				os.Exit(93)
			}
		}
		for i := 0; i < 100000; i++ {
			if _, err := s.PutObject("b", fmt.Sprintf("k/%d", i%3), []byte(fmt.Sprintf("v%d", i)), "text/plain", nil); err != nil {
				os.Exit(96)
			}
			// Renamed into place: the cut may exit the process from the consolidation goroutine at any time.
			os.WriteFile(acked+".tmp", []byte(strconv.Itoa(i)), 0o600)
			os.Rename(acked+".tmp", acked)
			if i%20 == 19 {
				res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
				if err != nil || s.ApplyHistoryPrune(&res) != nil {
					os.Exit(97)
				}
			}
		}
		os.Exit(94)
	}
	for _, cut := range []string{hookNamespaceBeforeFreeze, hookNamespaceFrozen, hookNamespaceCheckpointSynced,
		hookNamespaceCheckpointRenamed, hookNamespaceBeforeSwap, hookNamespaceSwapped} {
		t.Run(cut, func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			mustOK(t, s.CreateBucket("b"))
			mustOK(t, s.Close())
			cmd := exec.Command(os.Args[0], "-test.run=^TestDF104DebtCheckpointCuts$")
			cmd.Env = append(os.Environ(), "ZEROS3_TEST_DF104_CHILD="+dir, "ZEROS3_TEST_DF104_CUT="+cut)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 93 {
				t.Fatalf("did not reach cut %s: %v %s", cut, err, out)
			}
			assertCheckpointState(t, dir)
			b, err := os.ReadFile(filepath.Join(dir, "acked"))
			mustOK(t, err)
			n, _ := strconv.Atoi(string(b))
			o := checkpointTestOpen(t, dir, true)
			for k := 0; k < 3 && k <= n; k++ {
				i := n - (n-k)%3 // the last acknowledged PUT of key k/(i%3)
				_, data, err := o.GetObject("b", fmt.Sprintf("k/%d", i%3))
				mustOK(t, err)
				if string(data) != fmt.Sprintf("v%d", i) && string(data) != fmt.Sprintf("v%d", i+3) {
					t.Fatalf("k/%d = %q, last acknowledged v%d", i%3, data, i)
				}
			}
			v, err := o.Verify(true)
			if err != nil || !v.OK() {
				t.Fatalf("verify: %v %+v", err, v.Issues)
			}
		})
	}
}
