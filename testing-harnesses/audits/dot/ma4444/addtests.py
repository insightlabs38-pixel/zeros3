from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text().replace('TestMA4434PhysicalInvalidation','TestMA4444QuietAppendInvalidation')
s=s.replace('"maps"', '"maps"\n"reflect"\n"runtime"\n"time"')
i=s.index('\n\tpack(tierWarm, 99)')
s=s[:i]+'''
    // Give a previously non-target record a cold-to-warm availability change
    // in the same native appendix, as a control that must not be skipped.
    special:=bytes.Repeat([]byte("unique wider 0 record/"),200)
    sp:=sha256.Sum256(special)
    want[hex.EncodeToString(sp[:])]=chunkWant{t:tierWarm,mask:1<<tierWarm}
    for j:=range a.packs{
        v,e:=s.classifyPack(a,int32(j),&tierTargets{want:want},nil);ok4434(t,e);base[int32(j)]=v
    }
    g:=newLiveGraph(16);g.flipP=map[[32]byte]struct{}{};g.chunks.hw=make([]tierHW,0,16)
    for _,d:=range append(append([][32]byte(nil),ds...),sp){
        i:=g.chunks.slot(d)
        if !g.chunks.add(i,1)||!g.chunks.shareAdd(i,tierWarm,1){t.Fatal("invalid warm liveness seed")}
    }
    s.graph=g; tg:=&tierTargets{g:g}
    pack(tierWarm,99)
    redundant:=s.packSnap()
    oldClass:=func(st *packState)map[int32]packClass{
        result:=map[int32]packClass{}
        for j:=range st.packs{if !st.isGone(uint32(j)){
            v,e:=s.classifyPack(st,int32(j),tg,nil);ok4434(t,e);result[int32(j)]=v
        }}
        return result
    }
    exercise:=func(label string,b *packState,expected int,positive bool){
        order:=make([]int32,len(b.packs));for j:=range order{order[j]=int32(j)}
        reset:=func(){s.place=&placeCache{g:g,st:a,cls:base}}
        reset();old,x:=s.ma4444PlaceRedoStock(b,tg)
        new,y:=s.placeRedo(b,tg)
        if !x||!y||len(old)==0||len(new)!=expected||(positive&&len(new)>=len(old)){t.Fatal("redo scope differs",label,x,y,len(old),len(new))}
        var pr PlacementReport
        got:=s.placeClasses(b,order,tg,&pr)
        if !reflect.DeepEqual(oldClass(b),got){t.Fatal("full classes differ",label)}
        t.Logf("MA4444 %s stock_redo=%d narrow_redo=%d classified=%d",label,len(old),len(new),pr.Classified)
    }
    exercise("redundant append",redundant,0,true)
    B,e:=s.newPackBuilder(tierWarm,nil,1);ok4434(t,e);defer B.Abort()
    B.Add(sp,special);f,rows,e:=B.Finish();ok4434(t,e);_,e=s.publishPack(tierWarm,f,rows);ok4434(t,e)
    extra:=s.packSnap()
    exercise("target becomes available",extra,2,true)
    g.flipP[ds[0]]=struct{}{}
    s.place=&placeCache{g:g,st:a,cls:base}
    old,x:=s.ma4444PlaceRedoStock(extra,tg);got,y:=s.placeRedo(extra,tg)
    if x!=y||!reflect.DeepEqual(old,got){t.Fatal("active flip fallback changed")}
    delete(g.flipP,ds[0])
    for r:=range 5{for j:=range 2{
        arm:=(r+j)%2
        var m,n runtime.MemStats;runtime.ReadMemStats(&m);stamp:=time.Now()
        var count int
        for range 20{
            s.place=&placeCache{g:g,st:a,cls:base}
            ord:=make([]int32,len(redundant.packs));for j:=range ord{ord[j]=int32(j)}
            if arm==0{
                flags,ok:=s.ma4444PlaceRedoStock(redundant,tg);if !ok{t.Fatal("stock fallback")}
                for k:=range flags{if _,e:=s.classifyPack(redundant,k,tg,nil);e!=nil{t.Fatal(e)};count++}
            }else{
                var pr PlacementReport;s.placeClasses(redundant,ord,tg,&pr);count+=pr.Classified
            }
        }
        dt:=time.Since(stamp).Nanoseconds();runtime.ReadMemStats(&n)
        t.Logf("MA4444 arm=%d round=%d class_calls=%d wall_ns=%d alloc=%d",arm,r,count,dt,n.TotalAlloc-m.TotalAlloc)
    }}
'''+s[i+len('\n\tpack(tierWarm, 99)'):]
# This stage is scoped to real appends. Earlier snapshot masks remain in MA4434.
start=s.index('\n\tcompare("append redundant warm"')
s=s[:start]+'\n}\n'
a=s.index('\n\tcompare := func');b=s.index('\n    // Give a previously non-target',a)
s=s[:a]+s[b:]
s=s.replace('\n\t"maps"', '')
p.write_text(s)
