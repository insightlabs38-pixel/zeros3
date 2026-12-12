from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) ListPartsPage(')
b=s.index('// AbortMultipartUpload',a)
v=s[a:b]
old='nums := make([]int, 0, len(up.parts))'
assert v.count(old)==1
v=v.replace(old,'''if ma2407Mode!=0 {
        if page,ok:=ma2407SelectPartPage(up.parts,partNumberMarker,maxParts,ma2407Mode);ok {return page,nil}
    }
    '''+old)
s=s[:a]+'var ma2407Mode int\n\n'+v+'''// Comparison-only selectors over the same stable map; callers retain Store.mu.
// Return false for an unexpected map key so the legacy ordering can handle it.
func ma2407SelectPartPage(parts map[int]*multipartPart, marker, limit, mode int)(listPartsPage,bool) {
    var present [maxPartNumber/64+1]uint64
    if mode==2 {
        for n:=range parts {
            if n<1||n>maxPartNumber {return listPartsPage{},false}
            if n>marker {present[n/64] |= uint64(1)<<uint(n%64)}
        }
    }
    first:=maxPartNumber+1
    if marker<maxPartNumber { first=max(1,marker+1) }
    result:=listPartsPage{parts:make([]*multipartPart,0,min(limit,len(parts),maxPartNumber-first+1))}
    var last int
    add:=func(n int)bool{
        if len(result.parts)==limit {
            result.truncated=true
            result.nextPartNumberMarker=last
            return false
        }
        result.parts=append(result.parts,parts[n])
        last=n
        return true
    }
    if mode==1 {
        // All actual writers and the journal reply enforce the part domain.
        for n:=first;n<=maxPartNumber;n++ {
            if _,ok:=parts[n];ok&&!add(n){break}
        }
        return result,true
    }
    for word,m:=range present {
        for m!=0 {
            n:=word*64+bits.TrailingZeros64(m)
            if !add(n) {return result,true}
            m &= m-1
        }
    }
    return result,true
}

'''+s[b:]
p.write_text(s)
