package main

import (
	"bytes"
	"fmt"
	"io"
	"reflect"
	"testing"
)

func TestMA3172MixedAppliedPrune(t *testing.T) {
	keep := 2
	frames := 0
	for _, useCandidate := range []bool{false, true} {
		t.Run(fmt.Sprint("candidate-", useCandidate), func(t *testing.T) {
			l := newAuthLab(t)
			type wantVersion struct {
				key  string
				body []byte
				id   string
			}
			var protected []wantVersion
			current := map[string][]byte{}
			for i := 0; i < 24; i++ {
				key := fmt.Sprintf("mixed/%02d", i)
				versions := 2
				if i%3 == 0 {
					versions = 5
				}
				for z := 0; z < versions; z++ {
					body := genRandomBytes(int64(i*17+z+8000), 1024+i+z)
					l.put(key, body)
					if z == versions-1 {
						current[key] = body
						continue
					}
					if z >= versions-1-keep {
						man, _, err := l.s.headServed("b", key)
						mustOK(t, err)
						protected = append(protected, wantVersion{key, body, man.manifestUUID})
					}
				}
			}
			// The archive journal mints a distinct version UUID for each
			// archived reference; the current manifest UUID is not it.
			ids := map[string]string{}
			for key := range current {
				archived, _, err := l.s.ListVersions("b", key)
				mustOK(t, err)
				for _, v := range archived {
					ids[v.manifestUUID] = v.versionID
				}
			}
			for i, p := range protected {
				id, ok := ids[p.id]
				if !ok {
					t.Fatal("protected fixture manifest never archived", p.key)
				}
				protected[i].id = id
			}

			mustOK(t, l.s.nsConsolidate(true))
			opts := historyPruneOptions{Bucket: "b", Prefix: "mixed/", KeepLast: &keep}
			want, err := l.s.ma3154StockPlan(opts)
			mustOK(t, err)
			got, err := l.s.PlanHistoryPrune(opts)
			mustOK(t, err)
			if !reflect.DeepEqual(got, want) || got.KeysMatched != 24 || got.HistoricalSelected != 16 {
				t.Fatalf("selection changed or fixture not mixed: got %d/%d and old %d/%d", got.KeysMatched, got.HistoricalSelected, want.KeysMatched, want.HistoricalSelected)
			}
			if !useCandidate {
				got = want
			}
			mustOK(t, l.s.applyHistoryPrune(&got, 256))
			if !got.Applied || got.VersionsPruned != 16 || got.JournalFrames < 2 {
				t.Fatal("apply did not remove exact selected records", got.VersionsPruned, got.JournalFrames)
			}
			if frames == 0 {
				frames = got.JournalFrames
			} else if frames != got.JournalFrames {
				t.Fatal("frame counts differ")
			}
			l.close()
			l.open()
			for k, want := range current {
				_, b, err := l.s.GetObject("b", k)
				mustOK(t, err)
				if !bytes.Equal(b, want) {
					t.Fatal("current changed on replay", k)
				}
			}
			counts := map[string]int{}
			for _, p := range protected {
				v, err := l.s.findHistoryVersion("b", p.key, p.id)
				mustOK(t, err)
				m, err := l.s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
				mustOK(t, err)
				b := ma3172Read(t, l.s, m)
				if !bytes.Equal(p.body, b) {
					t.Fatal("historical read changed", p.key)
				}
				counts[p.key]++
			}
			for k, n := range counts {
				versions, _, err := l.s.ListVersions("b", k)
				mustOK(t, err)
				if len(versions) != n {
					t.Fatal("wrong retained version count", k, len(versions), n)
				}
			}
			for _, v := range got.Versions {
				if _, err := l.s.findHistoryVersion("b", v.Key, v.VersionID); err == nil {
					t.Fatal("selected version survived", v.Key)
				}
			}
			t.Logf("MA3172 applied exact history candidate=%t current=%d retained=%d removed=%d frames=%d", useCandidate, len(current), len(protected), got.VersionsPruned, got.JournalFrames)
		})
	}
}

func ma3172Read(t *testing.T, s *Store, m manifestV1) []byte {
	t.Helper()
	r := s.openObjectReader(m, byteRange{0, m.TotalLength - 1})
	defer r.close()
	var b []byte
	for {
		x, e := r.next()
		b = append(b, x...)
		if e == io.EOF {
			return b
		}
		mustOK(t, e)
	}
}
