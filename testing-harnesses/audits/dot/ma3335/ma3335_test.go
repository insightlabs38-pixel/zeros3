package main

import (
    "fmt"
    "os"
    "syscall"
    "testing"
    "time"
)

func TestMA3335MaturePrefixWake(t *testing.T) {
    g1CDCSpecific(t, "loose CDC chunks and real online pack groups")
    for mode:=range 3{
        t.Run(fmt.Sprint(mode),func(t *testing.T){
            dir:=t.TempDir()
            s:=b4OpenMaint(t,dir)
            defer s.Close()
            mustOK(t,s.CreateBucket("b"))
            want:=map[string][]byte{}
            df85Put(t,s,want,"seed",df72Text(1,2<<10))
            s.sealSegments()
            now:=time.Now().Add(-time.Minute).Truncate(time.Second)
            ancient,young:=now.Add(-105*time.Hour),now.Add(-time.Hour)
            var placed [9]int64
            func(){
                orig:=smallObjectSegments
                smallObjectSegments=false
                defer func(){smallObjectSegments=orig}()
                for i:=range placed{
                    body:=make([]byte,1024)
                    for j:=range body{body[j]=byte(i*131+j*9)}
                    df85Put(t,s,want,fmt.Sprintf("p%02d",i),body)
                    p:=s.chunkPath(sha256Sum(body))
                    fi,e:=os.Lstat(p)
                    mustOK(t,e)
                    placed[i]=fi.Sys().(*syscall.Stat_t).Blocks*512
                    when:=ancient
                    if i==8{when=young}
                    mustOK(t,os.Chtimes(p,when,when))
                }
            }()
            opts:=df72TestOpts()
            opts.RecompressRaw=false
            target:=max(opts.TargetBytes,1<<20)
            rec:=packRecHdr(s.packFormatV2())+packIndexEntrySize
            rent:=archiveMinBenefit*float64(segMinSealBytes)*segRotateRentHours
            var alloc,packed int64
            var earliest,final time.Time
            for i,n:=range placed{
                alloc+=n
                packed+=1024+rec
                gain:=alloc-packed-segPackCost*(1+packed/target)
                if gain<=0||float64(gain)<archiveMinBenefit*float64(alloc){continue}
                when:=ancient
                if i==8{when=young}
                at:=when.Add(time.Duration(min(rent/float64(gain),24*365*100)*float64(time.Hour)))
                if earliest.IsZero()||at.Before(earliest){earliest=at}
                if i==8{final=at}
            }
            if !now.Before(earliest)||final.Sub(earliest)<24*time.Hour{
                t.Fatalf("fixture not two unpaid cohorts: now=%v early=%v final=%v",now,earliest,final)
            }
            prior:=maintNow
            maintNow=func()time.Time{return now}
            defer func(){maintNow=prior}()
            ma3335Earliest.Store(mode>0)
            ma3335Persist.Store(mode==2)
            defer ma3335Earliest.Store(false)
            defer ma3335Persist.Store(false)
            before:=df85Pass(t,s,opts)
            expected:=final
            if mode>0{expected=earliest}
            if before.LooseDue==nil||!before.LooseDue.Equal(expected)||before.LoosePacked!=0{
                t.Fatalf("wrong deadline: got %v want %v, packed %d",before.LooseDue,expected,before.LoosePacked)
            }
            quiet:=s.maintIdleAt.Load()
            if quiet==nil||!before.foundNothing(){t.Fatalf("fixture did not leave a quiet pass: %+v",before)}
            saved:=quiet.due
            if mode==2 && !saved.Equal(earliest) || mode<2 && !saved.IsZero(){
                t.Fatalf("unexpected persisted idle deadline mode=%d due=%v",mode,saved)
            }
            again:=df85Pass(t,s,opts)
            quiet=s.maintIdleAt.Load()
            if again.LooseDue==nil||!again.LooseDue.Equal(expected)||quiet==nil||!quiet.due.Equal(saved){
                t.Fatal("quiet pass overwrote a previous idle deadline differently")
            }
            now=earliest.Add(time.Second)
            after:=df85Pass(t,s,opts)
            if after.LoosePacked!=8||after.LooseDropped!=8{
                t.Fatalf("earlier time did not mature exactly eight objects: packed=%d dropped=%d",after.LoosePacked,after.LooseDropped)
            }
            b4Check(t,s,want)
            t.Logf("MA3335 exact mode=%d persisted=%v reported_offset_hours=%.4f earlier_paid=8 delay_hours=%.4f",mode,!saved.IsZero(),expected.Sub(earliest).Hours(),final.Sub(earliest).Hours())
        })
    }
}
