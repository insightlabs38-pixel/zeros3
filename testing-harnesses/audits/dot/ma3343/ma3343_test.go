package main

import (
	"bytes"
	"fmt"
	"reflect"
    "slices"
	"strings"
	"testing"
)

func ma3343Rows(n int) []historyPruneVersion {
	out := make([]historyPruneVersion, n)
	for i := range out {
		out[i] = historyPruneVersion{Bucket: "b", Key: fmt.Sprintf("v/rôle-%06d", i/40), VersionID: fmt.Sprintf("12345678-1234-4321-8765-%012x", i)}
	}
	return out
}
func TestMA3343FrameParity(t *testing.T) {
	for _, bad := range []string{"none", "key", "bucket", "id", "caps", "empty"} {
		for _, limit := range []int{1, 80, 1024, 256 << 10} {
			r := ma3343Rows(137)
			switch bad {
			case "key":
				r[17].Key += "\xff"
			case "bucket":
				r[17].Bucket += "\xff"
			case "id":
				r[17].VersionID = "bad\xff"
			case "caps":
				r[17].VersionID = strings.ToUpper("abcdef01-1234-4321-8765-123456789abc")
			case "empty":
				r[17].Key = ""
			}
			old, e := buildPruneFrames(r, limit)
			mustOK(t, e)
			i := 0
			e = visitPruneFrames(r, limit, func(p journalPruneHistoryPayload, b []byte) error {
				if i >= len(old) || !bytes.Equal(b, old[i]) {
					t.Fatal("frame changed", bad, limit, i)
				}
				a, e := parsePruneHistoryPayload(old[i])
				actual, err := acceptEncodedPruneFrame(p, b)
				if fmt.Sprint(e) != fmt.Sprint(err) || !reflect.DeepEqual(a, actual) {
					t.Fatalf("typed payload changed %s/%d/%d: %v/%v", bad, limit, i, e, err)
				}
				i++
				return nil
			})
			mustOK(t, e)
			if i != len(old) {
				t.Fatal("lost frame", bad, limit, i, len(old))
			}
			t.Logf("MA3343 frame parity case=%s target=%d frames=%d", bad, limit, i)
		}
	}
    t.Log("MA3343 exact frame bytes and malformed/UTF-8 error behavior for all 24 cases")
}
func TestMA3343ErrorAfterCommit(t *testing.T) {
    dir,s:=pruneFixture(t,[]string{"a"},5)
    plan:=mustPrunePlan(t,s,historyPruneOptions{Bucket:"b",Key:"a",KeepLast:pruneKeep(2)})
    if len(plan.Versions)<3 {t.Fatal("needs three distinct removals")}
    initial:=pruneHistoryIDs(t,s,"b","a")
    if initial[0]!=plan.Versions[0].VersionID {t.Fatal("original sequence mismatch")}
    plan.Versions[1].VersionID="bad\xff"
    _,expected:=parsePruneHistoryPayload([]byte("{\"entries\":[{\"bucket\":\"b\",\"key\":\"a\",\"version_ids\":[\"bad\ufffd\"]}]}"))
    start:=s.journal.nextSeq
    err:=s.applyHistoryPrune(&plan,1)
    if expected==nil || fmt.Sprint(err)!=fmt.Sprint(expected) || plan.Applied || plan.JournalFrames!=1 || plan.VersionsPruned!=1 || s.journal.nextSeq!=start+1 {
        t.Fatalf("error/frame differs: %v / %v, seq %d vs %d, plan %+v",err,expected,s.journal.nextSeq,start,plan)
    }
    if !slices.Equal(pruneHistoryIDs(t,s,"b","a"),initial[1:]) {t.Fatal("wrong live prefix after error")}
    s.Close()
    got,e:=OpenStore(dir)
    mustOK(t,e)
    defer got.Close()
    if !slices.Equal(pruneHistoryIDs(t,got,"b","a"),initial[1:]) {t.Fatal("wrong replay prefix after error")}
    t.Log("MA3343 exact malformed second frame writes only first; live and replay match")
}
