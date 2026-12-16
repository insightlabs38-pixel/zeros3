from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
i=s.index("func (r *rawSampler) ma4236SavingOf(")
j=s.index("\nfunc repackRawSampleCoordinates",i)
p=s[i:j]
a=p.index("\n\tvar seen")
head=p[:p.index("\n",p.index("func "))] # one declaration line in gofmt'd input
assert head.count("ma4236SavingOf")==1
head=head.replace("ma4236SavingOf","ma4252NoCompact")
body='''
    if len(es)>65536 {return r.ma4236SavingOf(u,es,limit)}
    const stride=128
    var eligible [65536/64]uint64
    var ends [65536/stride]int64
    var total int64
    for i:=range es {
        e:=&es[i]
        if !isPackDict(e.codec) && r.live.has(e.sha) {
            eligible[i/64] |= 1<<uint(i%64)
            total+=int64(e.logical)
        }
        if i%stride==stride-1 {ends[i/stride]=total}
    }
    if total==0{return 0,nil}
    var picks [rawSampleStrata]int
    rng:=rand.New(rand.NewPCG(sealedPackKey(u.tier,u.ID),uint64(total)))
    for i,k:=range rawSampleOrder {
        lo,hi:=int64(k)*total/rawSampleStrata,(int64(k)+1)*total/rawSampleStrata
        at:=lo+rng.Int64N(max(1,hi-lo))
        group,_:=slices.BinarySearch(ends[:len(es)/stride],at+1)
        var off int64
        if group>0 {off=ends[group-1]}
        word:=group*2
        found := false
        for q:=word; q<word+2 && !found; q++ {
            for x:=eligible[q];x!=0;x&=x-1{
                j:=q*64+bits.TrailingZeros64(x)
                off+=int64(es[j].logical)
                if off>at{picks[i]=j;found=true;break}
            }
        }
        if !found {return 0,fmt.Errorf("sample coordinate outside live records")}
    }
'''
dst.write_text(s[:j]+ "\n"+head+body+p[a:]+s[j:])
