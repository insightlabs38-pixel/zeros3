"""Check exact native plans, records, resident capacity, and no hidden build substitutions."""
import collections as c,csv,re,statistics as s,sys
from pathlib import Path
def receipt(file,tag):
    t=Path(file).read_text().splitlines()
    assert t[-1]=="PASS",(file,t[-4:])
    x=[dict(re.findall(r"(\w+)=([^ ]+)",a.split(tag+" ",1)[1])) for a in t if tag+" " in a]
    assert len(x)==1,(file,tag,x)
    return x[0]
def measure_tape(path):
    ch=[(a,k,int(n)) for a,k,n in (x.split() for x in Path(path).read_text().splitlines())]
    assert ch[0][0]=="Q"
    cap=ch[0][2];resident={};pending=set();used=peak=0;cnt=c.Counter()
    for a,k,n in ch[1:]:
        cnt[a]+=1
        if a in "HBMJ":
            if a!="B":
                assert used<=cap,(path,a,used,cap)
                peak=max(peak,used)
        if a=="I":
            assert k not in resident
            resident[k]=n;used+=n
        elif a=="H":assert resident[k]==n and k not in pending
        elif a=="M":
            assert k not in resident and k not in pending
            pending.add(k)
        elif a=="J":assert k in pending
        elif a=="B":
            assert k not in resident
            pending.remove(k);resident[k]=n;used+=n
        elif a in "ED":
            assert resident.pop(k)==n
            used-=n
        elif a=="U":assert n>1
        else:raise ValueError(a)
    assert not pending and cnt["M"]==cnt["B"]
    assert used<=cap
    return cnt,max(peak,used),cap
strict=("family","procs","changes","applied","bridges","retired","written","prepared","batches","scheduled","potential_reads","potential_B","duplicate","duplicate_B","read_calls","read_B","records","record_B","samples","schedule","plan","rec")
idxkeys={"B":"builds","H":"hits","J":"joins","U":"union","E":"evictions","D":"bypasses","I":"seed"}
def read(f):
    return receipt(f,"MA65NATIVE"),receipt(f,"LR41INDEX")
def verify(a,b,f):
    ar,ai=a;br,bi=b
    assert all(ar[k]==br[k] for k in strict), (f,ar,br)
    assert int(ai["builds"])+int(ai["hits"])+int(ai["joins"])==int(bi["builds"])+int(bi["hits"])+int(bi["joins"]), (f,ai,bi)
    assert ai["union"]==bi["union"]
def report(o,count,scope,v,f,p):
    val=lambda j,k,section:s.median(int(q[j][section][k]) for q in p)
    arr=[int(x[1][0]["ns"])/int(x[0][0]["ns"]) for x in p]
    rr=lambda a:round(a,4)
    o.writerow((scope,f,v,count,val(0,"ns",0),val(1,"ns",0),rr(s.median(arr)),rr(min(arr)),rr(max(arr)),val(0,"alloc_B",0),val(1,"alloc_B",0),val(0,"builds",1),val(1,"builds",1),val(0,"build_B",1),val(1,"build_B",1),val(0,"build_ns",1),val(1,"build_ns",1),val(0,"union",1),val(1,"bypasses",1),p[0][0][0]["plan"],p[0][0][0]["rec"]))
o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
o.writerow(("scope","family","variant","pairs","stock_apply_ns","variant_apply_ns","ratio","min","max","stock_alloc_B","variant_alloc_B","stock_builds","variant_builds","stock_build_B","variant_build_B","stock_build_ns","variant_build_ns","union","bypasses","plan","record"))
if sys.argv[1]=="calibration":
    for f in ("text-wide","ladder-wide","binary-wide","fanout"):
        a=read(f"raw/calibrate-{f}.txt")
        for v in ("dead","future"):
            b=read(f"raw/calibrate-{v}-{f}.txt")
            verify(a,b,f)
            for prefix,r in (("",a),(v+"-",b)):
                cnt,peak,cap=measure_tape(f"raw/capture-{prefix}{f}.tape")
                assert all(cnt[k]==int(r[1][v_]) for k,v_ in idxkeys.items())
                assert peak<=cap==50331648
            report(o,1,"trace-validation",v,f,[(a,b)])
elif sys.argv[1]=="native":
    for f in ("text-wide","ladder-wide","binary-wide"):
        for v in ("dead","future"):
            p=[]
            for i in range(1,4):
                a,b=(read(f"raw/pair-{f}-{m}-{i}.txt") for m in ("stock",v))
                verify(a,b,f);p.append((a,b))
            report(o,3,"native-untraced",v,f,p)
    for f in ("df32","fanout"):
        a,b=(read(f"raw/serial-{f}-{m}.txt") for m in ("stock","future"))
        verify(a,b,f)
        if f=="df32":assert a[1]["builds"]==b[1]["builds"] and b[1]["bypasses"]=="0"
        report(o,1,"serial-control","future",f,[(a,b)])
else:raise ValueError(sys.argv[1])
