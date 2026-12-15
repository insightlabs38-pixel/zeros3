from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('// ListPartsPage returns');j=s.index('// AbortMultipartUpload',i)
a=s[i:j]
old='''// capped at maxParts entries. It re-sorts up.parts (a plain map) on every
// call rather than maintaining a separate index -- parts-per-upload is
// bounded by maxPartNumber (10000) and this mirrors the ordering approach
// ListParts and ListMultipartUploads already use, so a page is always
// correct even immediately after a part is replaced (UploadPart overwrites
// the map entry in place, so a replaced part number never appears twice).'''
new='''// capped at maxParts entries. The fast selectors read only the current
// part map under Store.mu; neither an index nor part pointers are cached.
// Very small or out-of-domain rosters retain the original sort.'''
assert a.count(old)==1
a=a.replace(old,new)
old='nums := make([]int, 0, len(up.parts))'
assert a.count(old)==1
a=a.replace(old,'''if len(up.parts)>=128 {
        if page,ok:=boundedMultipartPartPage(up.parts,partNumberMarker,maxParts);ok{return page,nil}
    }
    '''+old)
helper='''// boundedMultipartPartPage uses an ephemeral bitmap over the normal part
// numbers. If a cheap bounded numeric probe proves there is one further part,
// the page is final even if an out-of-domain key exists above the valid range.
func boundedMultipartPartPage(parts map[int]*multipartPart, marker, limit int) (listPartsPage,bool) {
    first:=maxPartNumber+1
    if marker<maxPartNumber {first=max(1,marker+1)}
    remaining:=maxPartNumber-first+1
    capacity:=min(limit,len(parts),remaining)
    var result listPartsPage
    var last int
    add:=func(n int) bool {
       if len(result.parts)==limit {
           result.truncated=true
           result.nextPartNumberMarker=last
           return false
       }
       result.parts=append(result.parts,parts[n])
       last=n
       return true
    }
    // In the valid domain, this many probes suffice for a complete page and
    // one lookahead. Never return the numeric probe's partial prefix.
    if marker>=0 && limit<len(parts) {
        bound:=min(remaining,limit+1+max(0,maxPartNumber-len(parts)))
        if bound<=len(parts)/3 {
            result.parts=make([]*multipartPart,0,capacity)
            for n:=first;n<first+bound;n++ {
                if _,ok:=parts[n];ok&&!add(n){return result,true}
            }
            result.parts=result.parts[:0]
        }
    }
    var present [maxPartNumber/64+1]uint64
    for n:=range parts {
        // Older journal-backed lists are allowed the exact existing sort
        // behavior if a roster has a key outside the normal domain.
        if n<1||n>maxPartNumber{return listPartsPage{},false}
        if n>marker{present[n/64]|=uint64(1)<<uint(n%64)}
    }
    if result.parts==nil{result.parts=make([]*multipartPart,0,capacity)}
    for w,m:=range present {
        for m!=0 {
            n:=w*64+bits.TrailingZeros64(m)
            if !add(n){return result,true}
            m &= m-1
        }
    }
    return result,true
}

'''
p.write_text(s[:i]+a+helper+s[j:])
