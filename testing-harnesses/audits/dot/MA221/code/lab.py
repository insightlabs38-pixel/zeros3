from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func planBundleChunks(')
s=s[:i]+'''var ma221Prefix12 bool

func bundleChunkOrder(a,b bundleChunkDesc) int {
	return bytes.Compare(a.sha[:],b.sha[:])
}

// All first-12-bit ranges have their final position after a count and
// in-place permutation. Comparator ordering within each range is exact.
func bundleSort1221(rows []bundleChunkDesc) {
	if !ma221Prefix12 || len(rows)<32768 || uint64(len(rows))>math.MaxUint32 {
		slices.SortFunc(rows,bundleChunkOrder)
		return
	}
	increasing,decreasing:=true,true
	for i:=1;i<64;i++ {
		k:=bundleChunkOrder(rows[(i-1)*(len(rows)-1)/63],rows[i*(len(rows)-1)/63])
		increasing,decreasing=increasing&&k<=0,decreasing&&k>=0
		if !increasing&&!decreasing {break}
	}
	if increasing||decreasing {
		slices.SortFunc(rows,bundleChunkOrder)
		return
	}
	var next,end [4096]uint32
	digit:=func(r bundleChunkDesc)uint16 {return binary.BigEndian.Uint16(r.sha[:2])>>4}
	for _,r:=range rows {next[digit(r)]++}
	var n uint32
	for j,count:=range next{
		if int(count)>len(rows)/3 {
			slices.SortFunc(rows,bundleChunkOrder)
			return
		}
		next[j]=n;n+=count;end[j]=n
	}
	for k:=range next{
		for next[k]<end[k]{
			i:=next[k]
			j:=digit(rows[i])
			if int(j)==k {next[k]++;continue}
			x:=next[j]
			rows[i],rows[x]=rows[x],rows[i]
			next[j]++
		}
	}
	begin:=uint32(0)
	for _,stop:=range end {
		if stop-begin>1{
			slices.SortFunc(rows[begin:stop],func(a,b bundleChunkDesc)int{
				if first:=cmp.Compare(binary.BigEndian.Uint64(a.sha[:8]),binary.BigEndian.Uint64(b.sha[:8])); first!=0{return first}
				return bytes.Compare(a.sha[8:],b.sha[8:])
			})
		}
		begin=stop
	}
}

'''+s[i:]
x='slices.SortFunc(descs, func(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) })'
assert s.count(x)==1
s=s.replace(x,'bundleSort1221(descs)')
Path(sys.argv[2]).write_text(s)
