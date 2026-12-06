#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
i=s.index('func selectNativeDict(')
# Keep the native admission logic and budget exactly up to sampling.
j=s.index('\n\t// Initial and COVER trials',i)
sc=s[i:j]
sc=sc.replace('func selectNativeDict(', 'func selectAnchors194(')
sc=sc.replace('maxDict int) *packDict','maxDict, width int) *packDict')
sc=sc.replace('var blocks, total int64','var total int64')
sc=sc.replace('\n\t\tblocks += max(1, (c.size+bs-1)/bs)','')
sc=sc.replace('var probe [][]byte','nprobe:=0')
sc=sc.replace('probe = append(probe, blk)','nprobe++')
sc=sc.replace('if len(probe) == 0','if nprobe == 0')
print('package main\nimport ("cmp";"slices")\n'+sc+'''
	var e *lzrcEncoder
	cands := []*packDict{nil, newNativeDictWith(legacyNativeDict(batch, read), batch, &e)}
	top:=min(maxDict,int(max(packDictMaxBytes,total/16)))
	sample:=4<<20
	if top>packDictMaxBytes{
		sample=min(32<<20,max(4<<20,64*top))
	}
	full:=coverPackDict(nativeDictSample(batch,read,sample),top)
	last:=0
	for _,n:=range []int{16<<10,packDictMaxBytes,len(full)}{
		n=min(n,len(full))
		if n<1<<10||n<=last{continue}
		last=n
		if d:=newNativeDictWith(full[len(full)-n:],batch,&e);d!=nil{
			cands=append(cands,d)
		}
	}
	if len(cands)==2&&cands[1]==nil{return nil}
	indices:=make([]int,len(batch))
	for i:=range indices{indices[i]=i}
	slices.SortStableFunc(indices,func(i,j int)int{return cmp.Compare(batch[i].size,batch[j].size)})
	n:=min(width,len(batch))
	if n<=0{return nil}
	type sampleRecord struct{
		body []byte
		floor, weight int
	}
	r:=make([]sampleRecord,0,n)
	ind:=newPackCompressor()
	for i:=range n{
		lo,hi:=i*len(batch)/n,(i+1)*len(batch)/n
		src,err:=read(batch[indices[(lo+hi-1)/2]].sum)
		if err!=nil||len(src)==0{
			return selectNativeDict(batch,read,maxDict)
		}
		out,_:=ind.encodeIndependent(src)
		r=append(r,sampleRecord{src,len(out),hi-lo})
	}
	var best *packDict
	var bestn int64
	for i,d:=range cands{
		if d==nil&&i!=0{continue}
		pc:=newPackCompressor()
		pc.native,pc.blockLog,pc.blk=true,nativeBlockLog,d
		var n int64
		if d!=nil{
			n=int64(2*len(d.stream)+len(nativeDictCopyMagic)+2*packRecordBytes)
		}
		for _,x:=range r{
			l:=x.floor
			if out,ok:=pc.encodeNative(x.body);ok{l=min(l,len(out))}
			n+=int64(l)*int64(x.weight)
		}
		if i==0||n<bestn{best,bestn=d,n}
	}
	return best
}''')
