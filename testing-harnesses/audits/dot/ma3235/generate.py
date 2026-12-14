from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:])
s=base.read_text()
a=s.index("func (s *Store) ListMultipartUploads(")
b=s.index("// multipartETag",a)
t=s[a:b]
needle="\tslices.SortFunc(out, func(a, b *multipartUpload) int {"
assert t.count(needle)==1
i=t.index(needle);k=t.index("\n\t})",i)+len("\n\t})")
t=t[:i]+'''    // Keep the same complete snapshot and lock duration. This only
    // changes work after unlock in the large, plain first-page case.
    if ma3235Fast.Load() && keyMarker==""&&delimiter==""&&prefix==""&&len(out)>=10000&&maxUploads<=len(out)/8 {
        out=ma3235Take(out,maxUploads+1)
    }
    slices.SortFunc(out,ma3235Compare)
'''+t[k:]
s=s[:a]+t+s[b:]
a=s.index("// multipartETag",a)
helper='''var ma3235Fast atomic.Bool

func ma3235Compare(a,b *multipartUpload)int {
    if c:=cmp.Compare(a.key,b.key);c!=0{return c}
    return cmp.Compare(a.uploadID,b.uploadID)
}

func ma3235Take(a []*multipartUpload,n int)[]*multipartUpload {
    if n>=len(a){return a}
    if n<=0{return a[:0]}
    lo,hi:=0,len(a)
    budget:=4*uint64(len(a))
    rank:=n-1
    for hi-lo>16{
        width:=hi-lo
        if uint64(width)>budget {
            slices.SortFunc(a[lo:hi],ma3235Compare)
            return a[:n]
        }
        budget-=uint64(width)
        x,y,z:=a[lo],a[(lo+hi)/2],a[hi-1]
        if ma3235Compare(x,y)>0{x,y=y,x}
        if ma3235Compare(y,z)>0{y,z=z,y}
        if ma3235Compare(x,y)>0{x,y=y,x}
        less,k,greater:=lo,lo,hi
        for k<greater{
            c:=ma3235Compare(a[k],y)
            if c<0{a[k],a[less]=a[less],a[k];less++;k++;continue}
            if c>0{greater--;a[k],a[greater]=a[greater],a[k];continue}
            k++
        }
        if rank<less{hi=less
        }else if rank>=greater{lo=greater
        }else{return a[:n]}
    }
    slices.SortFunc(a[lo:hi],ma3235Compare)
    return a[:n]
}

'''
# Keep the established typed sorter as the untouched baseline comparator.
orig=base.read_text()
old=orig[orig.index(needle,orig.index("func (s *Store) ListMultipartUploads(")):]
assert "return cmp.Compare(a.uploadID, b.uploadID)" in old.split("var lastGroupPrefix")[0]
out.write_text(s[:a]+helper+s[a:])
