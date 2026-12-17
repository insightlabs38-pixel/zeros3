package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"maps"
 "reflect"
 "runtime"
 "time"
	"testing"
)

func TestMA4738WholePlanner(t *testing.T) {
	for _, extra := range []int{0, 512, 1024} {
		t.Run(fmt.Sprint(extra), func(t *testing.T) {
			root := t.TempDir()
            r := newDF22Remote(t)
            defer closeRemoteStore(root)
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			must(s.CreateBucket("b"))
			const records = 65536
			b, e := s.newPackBuilder(tierCold, nil, records)
			must(e)
			var live []byte
			var refs []chunkRef
			buf := make([]byte, 128)
			for i := range records {
				binary.LittleEndian.PutUint64(buf, uint64(i+1))
				sum := sha256.Sum256(buf)
				b.addEncoded(sum, len(buf), buf, packCodecRaw)
				if i < 64 {
					live = append(live, buf...)
					refs = append(refs, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(buf))})
				}
			}
			file, entries, e := b.Finish()
			must(e)
			if len(entries) != records {
				t.Fatal("no wide physical pack")
			}
			if _, e = s.publishPack(tierCold, file, entries); e != nil {
				t.Fatal(e)
			}
			m := md5.Sum(live)
			man := buildManifestV1FromRefs(refs, int64(len(live)), sha256.Sum256(live), hex.EncodeToString(m[:]), "application/octet-stream", nil)
			_, _, e = s.publish(publicationIntent{bucket: "b", key: "refs", man: man})
			must(e)
			for i := range extra {
				if _, e = s.PutObject("b", fmt.Sprintf("roots/%d", i), []byte(fmt.Sprintf("small root %d", i)), "text/plain", nil); e != nil {
					t.Fatal(e)
				}
			}
			s.Close()
			s = nil
 df22Init(t, root, r, fmt.Sprintf("ma4738/wide/%d", extra))
			_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			must(e)
			oldResident := locResidentRecords
			locResidentRecords = 3000
			t.Cleanup(func() { locResidentRecords = oldResident })
			s, e = openStoreWith(root, true, true, false)
			must(e)
			s.locMergeWait()
			persisted := 0
			for _, ix := range s.packSnap().levels {
				if ix.run != nil {
					persisted++
				}
			}
			if persisted == 0 {
				t.Fatal("missing persisted locator level")
			}
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatalf("incomplete roots %+v", rr.Issues)
			}
			state := s.packSnap()
			old := func() map[string]bool {
				out := map[string]bool{}
				for _, u := range packUsagesForState(state, rr.liveSet()) {
					if u.LiveManifestRecords > 0 {
						out[u.ID] = true
					}
				}
				return out
			}
			n := rr.manTbl.len()
			wantLocator := extra <= 512
			if offloadUseManifestLocator(state, n) != wantLocator || offloadUseManifestLocator(state, n+65536) {
				t.Fatalf("unexpected 1/64 guard for %d manifests (want lookup=%t)", n, wantLocator)
			}
			if !maps.Equal(old(), offloadMetadataPacks(state, &rr)) || len(old()) == 0 {
				t.Fatal("metadata binding differs")
			}
			
            type member struct { ID,Cohort string; Size int64 }
            type plan struct { report RemoteOffloadReport; groups [][]member }
            type arm func(RemoteOffloadOptions,func([][]offloadMember))(RemoteOffloadReport,error)
            arms:=[]arm{s.offloadStockMA4738,s.offloadBinaryMA4738,s.offloadGuardMA4738,s.offloadBinaryMA4738}
            opt:=DefaultRemoteOffloadOptions()
            opt.BundleBelow,opt.BundleTarget=2<<20,5<<20
            read:=func(f arm) (v plan) {
                rep,e:=f(opt,func(gs [][]offloadMember){
                    for _,g:=range gs {
                        row:=make([]member,0,len(g))
                        for _,m:=range g { row=append(row,member{m.info.id,m.cohort,m.info.size}) }
                        v.groups=append(v.groups,row)
                    }
                })
                if e!=nil {t.Fatal(e)}
                v.report=rep
                return
            }
            want:=read(arms[0])
            if want.report.Packs==0 || len(want.groups)==0 || want.report.KeptMetadata==0 {t.Fatalf("nonrepresentative plan: %+v",want)}
            for round:=range 8 {
                for off:=range arms {
                    i:=(round+off)%len(arms)
                    runtime.GC()
                    var a,b runtime.MemStats
                    runtime.ReadMemStats(&a)
                    start:=time.Now()
                    for range 4 {
                        got:=read(arms[i])
                        if !reflect.DeepEqual(got,want) {t.Fatalf("plan changed arm=%d: %+v vs %+v",i,got,want)}
                    }
                    ns:=time.Since(start).Nanoseconds()
                    runtime.ReadMemStats(&b)
                    fmt.Printf("MA4738 manifests=%d locator=%t round=%d arm=%d packs=%d kept=%d alloc=%d ns=%d\n",n,wantLocator,round,i,want.report.Packs,want.report.KeptMetadata,b.TotalAlloc-a.TotalAlloc,ns)
                }
            }


		})
	}
}
