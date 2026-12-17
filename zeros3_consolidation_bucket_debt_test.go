package main

import (
	"fmt"
	"testing"
)

func TestConsolidationBucketOnlyCheckpoint(t *testing.T) {
	useProductionLayout(t)
	for _, deleting := range []bool{false, true} {
		t.Run(fmt.Sprintf("delete=%t", deleting), func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			mustOK(t, s.CreateBucket("stable"))
			mustOK(t, s.CreateBucket("last-doomed"))
			_, err = s.PutObject("stable", "existing", []byte("unchanged"), "", nil)
			mustOK(t, err)
			mustOK(t, s.nsConsolidate(true))
			start, size := df104Published(s)
			if start <= 0 {
				t.Fatal("no initial checkpoint")
			}
			for i := 0; s.journal.end.Load()-start <= size; i++ {
				b := fmt.Sprintf("churn-%06d", i)
				mustOK(t, s.CreateBucket(b))
				mustOK(t, s.DeleteBucket(b))
			}
			s.ns.wg.Wait()
			prior := s.journal.end.Load()
			df104LowDebtFloor(t, prior-start+1)
			mustOK(t, s.CreateBucket("stable")) // effective no-op
			if err := s.DeleteBucket("stable"); err != errBucketNotEmpty {
				t.Fatalf("nonempty deletion: %v", err)
			}
			if s.journal.end.Load() != prior {
				t.Fatal("no-op or failed mutation appended")
			}
			if deleting {
				mustOK(t, s.DeleteBucket("last-doomed"))
			} else {
				mustOK(t, s.CreateBucket("last-new"))
			}
			s.ns.wg.Wait()
			end, _ := df104Published(s)
			if end != s.journal.end.Load() || end <= prior {
				t.Fatalf("bucket-only debt not covered: prior=%d, covered=%d, journal=%d", prior, end, s.journal.end.Load())
			}
			want := nsDump(t, s)
			mustOK(t, s.Close())
			s = nil
			for _, adopt := range []bool{true, false} {
				reopened, err := openStore(dir, false, adopt)
				mustOK(t, err)
				got := nsDump(t, reopened)
				mustOK(t, reopened.Close())
				if got != want {
					t.Fatalf("adopt=%t replay differs", adopt)
				}
			}
		})
	}
}
