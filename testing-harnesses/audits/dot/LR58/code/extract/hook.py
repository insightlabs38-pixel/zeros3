"""A research-only locator hook on the pinned MA99 decoded-range core."""
from pathlib import Path
import sys
f=Path(sys.argv[1]);s=f.read_text()
a='''func repSSDecodeParsedRange(w io.Writer, rec *repSSRecipe, get repSSGetter, off, n int64, lim repSSLimits) (repSSRangeStats, error) {
	var st repSSRangeStats'''
b='''func repSSDecodeParsedRange(w io.Writer, rec *repSSRecipe, get repSSGetter, off, n int64, lim repSSLimits) (repSSRangeStats, error) {
	return lr58SSTRange(w,rec,get,off,n,lim,nil)
}

func lr58SSTRange(w io.Writer, rec *repSSRecipe, get repSSGetter, off,n int64, lim repSSLimits, locate func(int64)(int,int64,int64)) (repSSRangeStats,error) {
	var st repSSRangeStats'''
assert s.count(a)==1
s=s.replace(a,b)
a='''for first < len(rec.Blocks) {
		b := &rec.Blocks[first]
		next := pos + int64(b.CSize) + repSStrailerLen
		if next > off {
			break
		}
		pos = next
		r0 += int64(b.Entries)
		first++
	}'''
b='''if locate != nil {
		first,pos,r0=locate(off)
		if first<0 || first>len(rec.Blocks)||pos<0||pos>off||r0<0 {
			return st,repSSErrLimit
		}
	} else {
		for first < len(rec.Blocks) {
			b := &rec.Blocks[first]
			next := pos + int64(b.CSize) + repSStrailerLen
			if next > off {break}
			pos=next
			r0+=int64(b.Entries)
			first++
		}
	}'''
assert s.count(a)==1;s=s.replace(a,b); f.write_text(s)
