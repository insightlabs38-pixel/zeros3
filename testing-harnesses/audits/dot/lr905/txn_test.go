package main

import (
    "bytes"
    "crypto/sha256"
    "fmt"
    "io/fs"
    "os"
    "path/filepath"
    "sync"
    "syscall"
    "testing"
)

func lr905Disk(t *testing.T,dir string)(logical,physical int64){
    t.Helper()
    mustOK(t,filepath.WalkDir(dir,func(p string,ent fs.DirEntry,err error)error{
        if err!=nil{return err}
        if ent.IsDir(){return nil}
        fi,err:=ent.Info()
        if err!=nil{return err}
        if !fi.Mode().IsRegular(){return nil}
        logical+=fi.Size()
        physical+=fi.Sys().(*syscall.Stat_t).Blocks*512
        return nil
    }))
    return
}
func TestLR905NativeDuplicateRecoveryBytes(t *testing.T){
    for _,workers:=range []int{1,8}{
        t.Run(fmt.Sprint(workers),func(t *testing.T){
            useProductionLayout(t)
            df56Writer(t,true)
            dir:=t.TempDir()
            s,e:=OpenStore(dir)
            mustOK(t,e)
            defer s.Close()
            mustOK(t,s.CreateBucket("b"))
            before:=df56JournalSize(t,dir)
            const count=160
            jobs:=make(chan int,count)
            want:=map[string][]byte{}
            keys:=make([]string,count)
            bodies:=make([][]byte,count)
            for i:=range count{
                keys[i]=fmt.Sprintf("b/%03d",i)
                bodies[i]=bytes.Repeat([]byte{byte(i),0,5,16},513+i)
                want[keys[i]]=bodies[i]
                jobs<-i
            }
            close(jobs)
            var wg sync.WaitGroup
            errs:=make(chan error,count)
            for range workers{
                wg.Add(1)
                go func(){
                    defer wg.Done()
                    for i:=range jobs{
                        _,err:=s.PutObject("b",keys[i],bodies[i],"text/plain",nil)
                        if err!=nil{errs<-err}
                    }
                }()
            }
            wg.Wait()
            close(errs)
            for e:=range errs{mustOK(t,e)}
            if !s.txnOn(){t.Fatal("no actual unit publication")}
            units,e:=txnUnitsOf(dir,s.formatSnapshot(),false,nil)
            mustOK(t,e)
            vis:=journalBytes(t,dir)
            off,n,dup,unitBytes,maxN:=before,0,0,0,0
            for _,u:=range units{
                if u.off!=off || u.end()>int64(len(vis)) || !bytes.Equal(vis[u.off:u.end()],u.frames) ||
                    !bytes.Equal(vis[max(int64(0),u.off-txnTailBytes):u.off],u.tail){
                    t.Fatal("unit payload or predecessor did not match visible journal",u.off,off)
                }
                n+=int(u.n)
                maxN=max(maxN,int(u.n))
                off=u.end()
                dup+=len(u.frames)
                unitBytes+=txnFixedBytes+len(u.tail)+len(u.frames)
            }
            if n!=count || int64(len(vis))!=off || len(units)==0{t.Fatal("units did not cover the measured root commits",n,len(units),off,len(vis))}
            if workers==1&&len(units)!=count{t.Fatal("serial control unexpectedly grouped",len(units))}
            logBefore,blocksBefore:=lr905Disk(t,dir)
            damaged:=df56Image(t,dir,before)
            recovered:=df56Check(t,damaged,want)
            if recovered.txnRedone!=len(units) || !bytes.Equal(vis,journalBytes(t,damaged)){
                t.Fatal("lost visibility suffix did not recover byte-identically",recovered.txnRedone,len(units))
            }
            mustOK(t,recovered.Close())
            s.sealSegments()
            sealed,e:=txnUnitsOf(dir,s.formatSnapshot(),false,nil)
            mustOK(t,e)
            logAfter,blocksAfter:=lr905Disk(t,dir)
            if len(sealed)!=0 || !bytes.Equal(vis,journalBytes(t,dir)){t.Fatal("seal lost visibility or left replay units",len(sealed))}
            packDir,e:=s.ensurePackDir()
            mustOK(t,e)
            packs,e:=os.ReadDir(packDir)
            mustOK(t,e)
            witnesses:=map[int64]txnUnit{}
            framing:=int64(0)
            for _,p:=range packs{
                if p.IsDir()||filepath.Ext(p.Name())!=packFileSuffix{continue}
                path:=filepath.Join(packDir,p.Name())
                _,index,e:=verifyPackFile(path)
                mustOK(t,e)
                byDigest:=make(map[[32]byte]packEntry,len(index))
                for _,entry:=range index{byDigest[entry.sha]=entry}
                physically,e:=readTxnUnits(path,index,s.txnKey,s.txnTag)
                mustOK(t,e)
                for _,u:=range physically{
                    if _,ok:=witnesses[u.off];ok{t.Fatal("unexpected repeated physical unit",u.off)}
                    encoded:=encodeTxnUnit(s.txnKey,s.txnTag,u)
                    entry,ok:=byDigest[sha256.Sum256(encoded)]
                    if !ok||len(encoded)!=int(entry.stored){t.Fatal("unit is not accounted in sealed framing",u.off)}
                    framing+=int64(packIndexEntrySize)+packRecHdr(entry.v2)
                    witnesses[u.off]=u
                }
            }
            if len(witnesses)!=len(units){t.Fatal("sealed physical evidence differs",len(witnesses),len(units))}
            for _,u:=range units{
                now,ok:=witnesses[u.off]
                if !ok || now.first!=u.first || now.n!=u.n || !bytes.Equal(now.frames,u.frames)||!bytes.Equal(now.tail,u.tail){
                    t.Fatal("sealed physical unit differs",u.off)
                }
            }
            t.Logf("LR905 physical workers=%d sealed_authenticated_units=%d sealed_encoded_bytes=%d record_index_bytes=%d replay_candidates=%d",workers,len(witnesses),unitBytes,framing,len(sealed))
            t.Logf("LR905 exact workers=%d roots=%d units=%d maxgroup=%d duplicate_frame_bytes=%d unit_encoded_bytes=%d logical_before=%d logical_after=%d physical_before=%d physical_after=%d",workers,n,len(units),maxN,dup,unitBytes,logBefore,logAfter,blocksBefore,blocksAfter)
        })
    }
}
