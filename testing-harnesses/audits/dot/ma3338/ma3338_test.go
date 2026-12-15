package main

import (
    "bytes"
    "fmt"
    "slices"
    "sort"
    "testing"
    "unsafe"
)

func ma3338Compact(a []int)[]int{
    if len(a)>=8&&a[len(a)-1]-a[0]+1==len(a){return []int{^a[0],a[len(a)-1]+1}}
    return a
}
func ma3338Jobs(a []int,lo,hi,skip int,out *[8]int)int{
    n:=0
    if len(a)!=0&&a[0]<0{
        for i:=max(lo,^a[0]);i<min(hi+1,a[1])&&n<len(out);i++{
            if skip==0||i%(skip+1)!=0{out[n]=i;n++}
        }
    }else{
        for k:=sort.SearchInts(a,lo);k<len(a)&&a[k]<=hi&&n<len(out);k++{
            i:=a[k]
            if skip==0||i%(skip+1)!=0{out[n]=i;n++}
        }
    }
    return n
}

func TestMA3338ExhaustiveIndex(t *testing.T){
    checked:=0
    for mask:=range 1<<12{
        var a []int
        for i:=range 12{if mask&(1<<i)!=0{a=append(a,i)}}
        b:=ma3338Compact(a)
        for lo:=0;lo<=12;lo++{for hi:=lo;hi<=12;hi++{for skip:=range 3{
            var x,y [8]int
            n,m:=ma3338Jobs(a,lo,hi,skip,&x),ma3338Jobs(b,lo,hi,skip,&y)
            if n!=m||x!=y{t.Fatal(mask,lo,hi,skip,n,m,x,y)}
            checked++
        }}}
    }
    if checked!=1118208{t.Fatal(checked)}
    t.Logf("MA3338 exact immutable index model, %d range/cache-set cases",checked)
}

func ma3338Geometry(t *testing.T,label string,frames []xdFrame){
    t.Helper()
    var a []int
    for i,f:=range frames{if f.mode&xdModeLZRC!=0&&f.mode&xdModeDict==0{a=append(a,i)}}
    runs:=0
    for i,x:=range a{if i==0||x!=a[i-1]+1{runs++}}
    b:=ma3338Compact(a)
    for f:=range frames{
        var x,y [8]int
        n,m:=ma3338Jobs(a,f,min(f+31,len(frames)-1),2,&x),ma3338Jobs(b,f,min(f+31,len(frames)-1),2,&y)
        if n!=m||!slices.Equal(x[:n],y[:m]){t.Fatal(label,f)}
    }
    word:=int(unsafe.Sizeof(int(0)))
    t.Logf("MA3338 geometry case=%s frames=%d prefetchable=%d runs=%d stock_retained_indices=%d span_retained_indices=%d",label,len(frames),len(a),runs,cap(a)*word,cap(b)*word)
}

func TestMA3338NativeEncoderGeometry(t *testing.T){
    for _,size:=range []int{1<<20,3<<20}{
        older,base,target:=df16History(29,size)
        r0,r1:=df25Reloc(31,size)
        rnd:=genRandomBytes(33,size)
        for _,c:=range []struct{label string;base [][]byte; target []byte; lz bool}{
            {"json",[][]byte{base,older},target,true},
            {"json-deflate",[][]byte{base,older},target,false},
            {"reloc",[][]byte{r0},r1,true},
            {"random",[][]byte{rnd},append(slices.Clone(rnd[:size/2]),genRandomBytes(34,size/2)...),true},
        }{
            env:=df29Encode(t,c.base,c.target,c.lz)
            h,more,e:=xdParseHeader(env)
            if more||e!=nil{t.Fatal(e,more)}
            got,e:=df16EngineDecode(env,df16HeaderBases(t,env,c.base))
            if e!=nil||!bytes.Equal(got,c.target){t.Fatal(c.label,e)}
            ma3338Geometry(t,fmt.Sprintf("%s-%d",c.label,size),h.frames)
        }
    }
    l:=df42Lab(t)
    ds:=df42Deltas(t,l)
    if len(ds)<2{t.Fatal("missing migrated archive deltas",len(ds))}
    for k,d:=range ds{
        ma3338Geometry(t,"migrated-"+k,d.hdr.frames)
        want:=l.want[k]
        if !bytes.Equal(df42ReadServed(t,l,k,byteRange{0,int64(len(want))-1}),want){t.Fatal(k)}
    }
    t.Log("MA3338 exact actual native envelopes and served archive bytes")
}
