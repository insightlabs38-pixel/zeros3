from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text();d=Path(sys.argv[2])
def sub(x,y):
 global p
 assert p.count(x)==1,(x,p.count(x))
 p=p.replace(x,y)
sub('''\tidVals []uint64 // the set's mapped values, sorted; nil until the set is read''','''    idVals []uint64 // the set's mapped values, sorted; either representation is loaded
    idVals32 []uint32''')
sub('''\tvals := set.values()
\tif uint64(len(vals)) != n {
\t\treturn errStateRun
\t}
\tix.idN, ix.idP, ix.idVals = n, p, vals''','''    narrow,wide,complete := set.stateValues32()
    if !wide {
        if !complete { return errStateRun }
        ix.idN,ix.idP,ix.idVals,ix.idVals32 = n,p,nil,narrow
        return nil
    }
    vals := set.values()
    if uint64(len(vals)) != n { return errStateRun }
    ix.idN,ix.idP,ix.idVals,ix.idVals32 = n,p,vals,nil''')
a=p.index('// mayHaveID reports')
helper='''// stateValues32 decodes directly when the native mapped range fits 32 bits.
 // An anomalous width uses the incumbent wide decoder; an incomplete code is incomplete in either representation.
func (s streamSet) stateValues32() (out []uint32,wide,complete bool) {
    if s.n<0 || s.p>31 || uint64(s.n)>(uint64(math.MaxUint32)+1)>>s.p {return nil,true,false}
    out=make([]uint32,0,s.n)
    at,end:=0,8*len(s.bits);v:=uint64(0)
    for range s.n {
        for {
            if at>=end {return nil,false,false}
            one:=s.bits[at/8]>>(7-at%8)&1==1
            if at++;!one {break}
            v+=1<<s.p
            if v>math.MaxUint32 {return nil,true,false}
        }
        if at+int(s.p)>end {return nil,false,false}
        low:=uint64(0)
        for range s.p {low=low<<1|uint64(s.bits[at/8]>>(7-at%8)&1);at++}
        v+=low
        if v>math.MaxUint32 {return nil,true,false}
        out=append(out,uint32(v))
    }
    return out,false,true
}

'''
p=p[:a]+helper+p[a:]
sub('''\twant, _ := bits.Mul64(streamHash(id), ix.idN<<ix.idP)
\t_, found := slices.BinarySearch(ix.idVals, want)''','''    want, _ := bits.Mul64(streamHash(id), ix.idN<<ix.idP)
    if ix.idVals32 != nil {
        if want>math.MaxUint32 {return false}
        _,found:=slices.BinarySearch(ix.idVals32,uint32(want))
        return found
    }
    _, found := slices.BinarySearch(ix.idVals, want)''')
sub('if ix.idVals != nil || ix.run.IDs == 0 {','if ix.idVals != nil || ix.idVals32 != nil || ix.run.IDs == 0 {')
(d/'candidate.go').write_text(p)
