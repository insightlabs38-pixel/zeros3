package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMA26LiveAppendReceipt(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprint(grouped), func(t *testing.T) {
			if grouped {
				t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
			} else {
				t.Setenv("ZEROS3_JOURNAL_FORMAT", "")
			}
			s := ma26Store(t)
			for i := 0; i < 256; i++ {
				if e := s.CreateBucket(fmt.Sprintf("activity-initial-%06d", i)); e != nil {
					t.Fatal(e)
				}
			}
			finished := make(chan error, 1)
			go func() {
				for i := 0; i < 256; i++ {
					if e := s.CreateBucket(fmt.Sprintf("activity-append-%06d", i)); e != nil {
						finished <- e
						return
					}
				}
				finished <- nil
			}()
			for i := 0; i < 12; i++ {
				r, e := inspectJournal(s.root)
				if e != nil || r == nil {
					t.Error("bounded ordinary live inspect", e)
					break
				}
				f, e := os.Open(filepath.Join(s.root, "journal", "visibility.log"))
				if e != nil {
					t.Error(e)
					break
				}
				h := sha256.New()
				count, e := io.Copy(h, io.NewSectionReader(f, 0, r.Bytes))
				f.Close()
				if e != nil || count != r.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != r.SHA256 {
					t.Error("append-only prefix hash changed", grouped, i, e)
				}
			}
			if e := <-finished; e != nil {
				t.Fatal(e)
			}
		})
	}
}
