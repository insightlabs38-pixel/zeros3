from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA4582SignedParityRangeProof','TestMA4606SignedParityCoalescing')
j=s.index(' valid:=0')
k=s.index('\ntype peer4582 ',j)
s=s[:j]+'''	var candidates []struct {lo,hi int64; sum [32]byte}
	for _,en:=range entries{
		o:=int64(en.off)
		if o>=packParityBlock{break}
		ent,ok:=idx.find(en.off)
		if !ok||ent.kind!=remoteReadRaw{t.Fatal("expected raw proof")}
		g,n:=rawGrid(o,int64(en.logical),idx.align,idx.rawLog)
		for k:=int64(0);k<n;k++{
			lo:=o
			if k>0{lo=g+(k-1)<<idx.rawLog}
			hi:=min(o+int64(en.logical),g+k<<idx.rawLog)
			if hi>packParityBlock||hi<=lo{continue}
			candidates=append(candidates,struct{lo,hi int64;sum [32]byte}{lo,hi,[32]byte(ent.data[k*sha256.Size:])})
		}
	}
	if len(candidates)<50{t.Fatal("too few native proofs",len(candidates))}
	for _,shape:=range []string{"cohort","scatter"}{
		var selected []struct{lo,hi int64;sum [32]byte}
		for i:=0;i<12;i++{
			k:=i
			if shape=="scatter"{k=i*(len(candidates)-1)/11}
			selected=append(selected,candidates[k])
		}
		spans:=make([][2]int64,len(selected))
		for i,q:=range selected{spans[i]=[2]int64{q.lo,q.hi}}
		t.Logf("MA4606 shape=%s proof_spans=%v",shape,spans)
		for _,gap:=range []int64{-1,0,16<<10,64<<10}{
			var windows [][2]int64
			for _,q:=range selected{
				if len(windows)>0&&gap>=0&&q.lo<=windows[len(windows)-1][1]+gap{
					windows[len(windows)-1][1]=max(windows[len(windows)-1][1],q.hi)
				}else{
					windows=append(windows,[2]int64{q.lo,q.hi})
				}
			}
			before:=client.snapshot()
			exact:=0
			var delivered, helpers int64
			for _,w:=range windows{
				block,tmp:=make([]byte,w[1]-w[0]),make([]byte,w[1]-w[0])
				offset:=int64(lenPackParityHeader+packParityMembers*sha256.Size)+w[0]
				_,e=paritySource.ReadAt(block,offset);must(e)
				for peer:=int64(1);peer<packParityMembers;peer++{
					_,e=dataSource.ReadAt(tmp,peer*packParityBlock+w[0]);must(e)
					subtle.XORBytes(block,block,tmp)
				}
				helpers+=int64(len(block))*packParityMembers
				for _,q:=range selected{
					if q.lo<w[0]||q.hi>w[1]{continue}
					got:=block[q.lo-w[0]:q.hi-w[0]]
					want:=data[q.lo:q.hi]
					if sha256.Sum256(got)!=q.sum||!bytes.Equal(got,want){t.Fatal("output proof or bytes",shape,gap)}
					exact++
					delivered+=int64(len(got))
				}
			}
			after:=client.snapshot()
			if exact!=len(selected)||after.Gets-before.Gets!=int64(len(windows)*packParityMembers)||after.GetBytes-before.GetBytes!=helpers{
				t.Fatal("signed range accounting",shape,gap,exact,len(windows),before,after)
			}
			t.Logf("MA4606 shape=%s gap=%d windows=%d exact=%d output=%d gets=%d fetched=%d",shape,gap,len(windows),exact,delivered,after.Gets-before.Gets,helpers)
		}
	}
}
'''+s[k:]
b.write_text(s)
