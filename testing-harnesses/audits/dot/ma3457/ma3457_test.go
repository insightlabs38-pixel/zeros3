package main

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestMA3457NativeSignedLostSuffix(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	old := segTargetBytes
	segTargetBytes = 64 << 20
	defer func() { segTargetBytes = old }()
	for _, n := range []int{128, 1024} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			val := func(i int) []byte { return []byte(fmt.Sprintf("byte-exact lost suffix source row %05d", i)) }
			for i := 0; i < n; i++ {
				_, e := s.PutObject("b", fmt.Sprintf("k/%05d", i), val(i), "text/plain", nil)
				mustOK(t, e)
			}
			format := s.formatSnapshot()
			want := nsDump(t, s)
			mustOK(t, s.Close())
			units, e := txnUnitsOf(root, format, false, nil)
			mustOK(t, e)
			if len(units) != n {
				t.Fatal("must have an actual complete native redo roster")
			}
			off := units[0].off
			exp := df56Read(t, filepath.Join(root, "journal", "visibility.log"))
			if got := units[len(units)-1].end() - off; (n == 128) != (got < 64<<10) {
				t.Fatal("guard fixture is on the wrong side of threshold")
			}
			d := df56Image(t, root, off)
			o, e := OpenStore(d)
			mustOK(t, e)
			defer o.Close()
			if o.txnRedone != n || nsDump(t, o) != want || !bytes.Equal(df56Read(t, filepath.Join(d, "journal", "visibility.log")), exp) {
				t.Fatal("same redo count, namespace and journal required")
			}
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			const region = "us-east-1"
			ts := httptest.NewServer(NewServer(o, creds, region))
			defer ts.Close()
			for i := 0; i < n; i += n / 16 {
				got := getSyncObjectBytes(t, ts, creds, region, "b", fmt.Sprintf("k/%05d", i))
				if !bytes.Equal(got, val(i)) {
					t.Fatal("wrong signed recovered bytes")
				}
			}
		})
	}
	t.Log("MA3457 exact: native small and large missing suffixes retain original journal and signed bytes")
}
