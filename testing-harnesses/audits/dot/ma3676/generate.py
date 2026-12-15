from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (d *authDeltaBody) prefetchFrames(')
j=s.index('var next atomic.Int32',i)
p=s[i:j]
a0=p.index('	var jobs []job')
stock=p[a0:]
assert 'if len(jobs) < 2' in stock
p=p[:a0]+'''	var jobs []job
	if ma3676PrefetchRoster {
		var picked [8]int
		n:=0
		for k:=sort.SearchInts(d.pf,lo); k<len(d.pf)&&d.pf[k]<=hi&&n<len(picked);k++{
			i:=d.pf[k]
			if _,ok:=d.frames[i];ok||d.c.pc!=nil&&(d.cprogs[i]!=nil||d.c.pc.has(xdProgKey{d.progKey(),int32(i),0})){continue}
			if d.c.fp!=nil&&d.c.fp.hasFrame(authFrameKey{d.rec.SHA,d.rec.Gen,int32(i)}){continue}
			picked[n]=i;n++
		}
		if n<2{return}
		jobs=make([]job,n)
		for k,i:=range picked[:n]{
			f:=d.hdr.frames[i]
			buf:=make([]byte,f.plen)
			if _,err:=d.blob.ReadAt(buf,f.poff);err!=nil&&!(err==io.EOF&&int64(len(buf))==f.plen){return}
			jobs[k]=job{i:i,buf:buf}
		}
	}else{
'''+stock.replace('	var jobs []job\n','',1)+'''	}
	'''
b.write_text(s[:i]+'var ma3676PrefetchRoster bool\n\n'+p+s[j:])
