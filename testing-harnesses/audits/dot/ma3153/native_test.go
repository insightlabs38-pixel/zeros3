package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"testing"
)

func TestMA3153ScrubAcrossPublish(t *testing.T) {
	for _, lane := range []string{"before", "after", "stable"} {
		t.Run(lane, func(t *testing.T) {
			dir := t.TempDir()
			s := b4OpenMaint(t, dir)
			defer s.Close()
			type staged struct {
				b    *packBuilder
				path string
				rows []packEntry
				id   string
				body []byte
			}
			var packs []staged
			for j := 0; j < 3; j++ {
				body := b4Body(315300+j, (11+j*3)<<10)
				b, err := s.newPackBuilder(tierHot, nil, 1)
				mustOK(t, err)
				b.Add(sha256.Sum256(body), body)
				path, rows, err := b.Finish()
				mustOK(t, err)
				packs = append(packs, staged{b, path, rows, hex.EncodeToString(b.sum[:]), body})
			}
			sort.Slice(packs, func(i, j int) bool { return packs[i].id < packs[j].id })
			publish := func(i int) packInfo {
				x := packs[i]
				info, err := s.publishPackExact(tierHot, x.path, x.rows, &x.b.sum)
				mustOK(t, err)
				if x.id != info.id {
					t.Fatal("published pack differs from preregistered order")
				}
				return info
			}
			var first packInfo
			var required []int
			switch lane {
			case "before":
				first = publish(1)
				publish(2)
				required = []int{0, 1, 2}
			default:
				first = publish(0)
				publish(1)
				required = []int{0, 1}
			}
			f := s.formatSnapshot().StoreFormatVersion
			a, err := scrubSealedPacks(dir, f, first.size, 4, "")
			mustOK(t, err)
			if a.Packs != 1 || a.Last != "hot/"+first.id || a.AssignedBytes != first.size || a.Next == "" || a.IssueCount != 0 {
				t.Fatal("invalid initial bounded verification")
			}
			missing := 0
			switch lane {
			case "before":
				publish(0)
				missing = 1
			case "after":
				publish(2)
				required = append(required, 2)
			}
			b, err := scrubSealedPacks(dir, f, 0, 4, a.Last)
			mustOK(t, err)
			all, err := scrubSealedPacks(dir, f, 0, 4, "")
			mustOK(t, err)
			if b.IssueCount != 0 || all.IssueCount != 0 || a.Packs+b.Packs+missing != all.Packs || all.Packs != len(required) {
				t.Fatalf("unexpected observed coverage: %+v %+v %+v", a, b, all)
			}
			if missing == 0 && a.AssignedBytes+b.AssignedBytes != all.AssignedBytes {
				t.Fatal("suffix or stable scan lost assigned bytes")
			}
			if missing == 1 && a.AssignedBytes+b.AssignedBytes >= all.AssignedBytes {
				t.Fatal("lower-sorting append unexpectedly counted")
			}
			for _, i := range required {
				row := packs[i]
				got, err := s.casRead(sha256.Sum256(row.body))
				mustOK(t, err)
				if !bytes.Equal(got, row.body) {
					t.Fatal("readback differs")
				}
			}
			t.Logf("MA3153_LANE name=%s partial_packs=%d final_packs=%d outside_previous_cursor=%d signed_fixture=false", lane, a.Packs+b.Packs, all.Packs, missing)
		})
	}
	t.Log("MA3153 exact native membership cases=3")
}
