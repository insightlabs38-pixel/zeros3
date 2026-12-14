package main

import (
    "bytes"
    "cmp"
    "errors"
    "fmt"
    "math/rand/v2"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "slices"
    "testing"
)

func ma3095PackDisk(s *Store)(logical,physical int64){
    dir,e:=s.ensurePackDir()
    if e!=nil{return 0,0}
    entries,e:=os.ReadDir(dir)
    if e!=nil{return 0,0}
    for _,f:=range entries{
        if !f.IsDir()&&strings.HasSuffix(f.Name(),packFileSuffix){
            if i,e:=f.Info();e==nil{logical+=i.Size();physical+=allocatedBytes(filepath.Join(dir,f.Name()))}
        }
    }
    return
}
func TestMA3095SealDebt(t *testing.T){
    t.Setenv("ZEROS3_PACK_FORMAT","1")
    for _,size:=range []int{256,2048,8192,65536}{
       t.Run(fmt.Sprint(size),func(t *testing.T){
        df56Writer(t,true)
        s,ts,sign:=z209Server(t,"us-east-1")
        must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
        must(s.CreateBucket("bkt"))
        seed:=rand.New(rand.NewPCG(3095,uint64(size)))
        data:=map[string][]byte{}
        var deleted []string
        for i:=0;i<144;i++{
            key:=fmt.Sprintf("release/%s/%04d",strings.Repeat("component/",13),i)
            b:=df56Body(seed,size+i%11);data[key]=b
            _,e:=s.PutObject("bkt",key,b,"application/octet-stream",nil);must(e)
            if i<112 {deleted=append(deleted,key)}
        }
        for i:=0;i<3;i++{
            code,body:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",deleteRequestXML(true,deleted[i*37:min((i+1)*37,112)]...))
            if code!=200||strings.Contains(body,"<Error>"){t.Fatalf("signed delete %d %.200s",code,body)}
        }
        code,_:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",deleteRequestXML(true,deleted[111:]...))
        if code!=200{t.Fatal("last delete failed",code)}
        if !s.txnOn()||s.txnUnits.Load()==0 {t.Fatal("txn path was not used")}
        var checkedUnits int64
        units,e:=txnUnitsOf(s.root,s.formatSnapshot(),true,&segScanMemo{});must(e)
        for _,u:=range units{checkedUnits+=int64(len(u.frames)+len(u.tail)+txnFixedBytes)}
        if checkedUnits==0{t.Fatal("no authenticated open units")}
        unitCount:=len(units)
        sealed,e:=s.segs.rotate(func(uint64,[]packEntry,int64)bool{return true});must(e)
        if sealed<=0{t.Fatal("expected real segment seal",sealed)}
        if units,e=txnUnitsOf(s.root,s.formatSnapshot(),true,&segScanMemo{});e!=nil||len(units)!=0{t.Fatalf("sealed units still replay sources: %d %v",len(units),e)}
        rr,e:=s.computeReachability(true);must(e)
        if !rr.deletionSafe(){t.Fatal("fixture not exact enough for safe rewrite",rr.Issues)}
        live:=rr.liveSet()
        usages:=s.packUsagesLive(live)
        if len(usages)!=1{t.Fatalf("fixture wanted one sealed pack, got %d",len(usages))}
        u:=usages[0]
        // The real seal indexes every segment record, including unit copies.
        // Confirm that the fixture has only those dead records, not ordinary
        // unreachable user data, before attributing reclaim to the units.
        if u.DeadRecords!=unitCount || u.DeadBytes!=checkedUnits{
            t.Fatalf("unit/data attribution differs: dead=%d/%d units=%d/%d",u.DeadRecords,u.DeadBytes,unitCount,checkedUnits)
        }
        pi:=s.packSnap().packs[u.idx]
        _,entries,e:=verifyPackFile(pi.path);must(e)
        k,e:=loadTxnKey(s.root);must(e)
        sealedUnits,e:=readTxnUnits(pi.path,entries,k,txnStoreTag(s.formatSnapshot().StoreID));must(e)
        if len(sealedUnits)!=unitCount{t.Fatalf("verified sealed unit count=%d want=%d",len(sealedUnits),unitCount)}
        slices.SortFunc(entries,func(a,b packEntry)int{return cmp.Compare(a.off,b.off)})
        // Physical geometry only. The existing pack hash covers these bytes;
        // no holes are punched and this is not compatible reclamation.
        blockOnly,lo,hi:=int64(0),int64(0),int64(0)
        flush:=func(){blockOnly+=max(int64(0),hi/4096-(lo+4095)/4096)*4096}
        dead:=0
        for _,e:=range entries{
            if live.has(e.sha){continue}
            dead++
            start,end:=int64(e.off)-e.recHdr(),int64(e.off)+int64(e.stored)
            if lo==0 {lo,hi=start,end;continue}
            if start==hi {hi=end;continue}
            flush();lo,hi=start,end
        }
        flush()
        if dead!=unitCount{t.Fatalf("scan disagrees on retired unit count: %d vs %d",dead,unitCount)}
        stock:=selectRepackPacks(usages,defaultRepackMaxLivePercent,false)
        bytesBefore,extentsBefore:=ma3095PackDisk(s)
        var result RepackResult
        enc:=packEncoding{isolate:true}
        must(s.replacePacksLive([]packUsage{u},live,defaultPackTargetBytes,enc,&result))
        bytesAfter,extentsAfter:=ma3095PackDisk(s)
        if bytesAfter>=bytesBefore{t.Fatalf("forced raw rewrite did not reclaim pack bytes: %d vs %d",bytesBefore,bytesAfter)}
        must(s.Close())
        re,e:=OpenStore(s.root);must(e);defer re.Close()
        for i:=0;i<144;i++{
            key:=fmt.Sprintf("release/%s/%04d",strings.Repeat("component/",13),i)
            want:=data[key]
            if i<112{
                vs,cur,e:=re.ListVersions("bkt",key);must(e)
                if cur!=nil||len(vs)!=1{t.Fatalf("history lost %d",i)}
                m,e:=re.readVerifiedManifest(vs[0].manifestUUID,vs[0].manifestSHA256);must(e)
                got,e:=re.readManifestRange(m,byteRange{start:0,end:int64(len(want)-1)});must(e)
                if !bytes.Equal(got,want){t.Fatalf("history payload changed %d",i)}
                if _,_,e:=re.HeadObject("bkt",key);!errors.Is(e,errNoSuchKey){t.Fatalf("deleted key reappeared %d: %v",i,e)}
            }else{
                _,got,e:=re.GetObject("bkt",key);must(e)
                if !bytes.Equal(got,want){t.Fatalf("current payload changed %d",i)}
            }
        }
        t.Logf("MA3095_PACK payload=%d units=%d reported-reclaim=%d stock-picks=%d size=%d -> %d extents=%d -> %d copied=%d aligned-geometry=%d checked=144",
               size,checkedUnits,u.Reclaimable,len(stock),bytesBefore,bytesAfter,extentsBefore,extentsAfter,result.BytesWritten,blockOnly)
       })
    }
    t.Log("MA3095 exact protected histories and current payloads after raw rewrite")
}
