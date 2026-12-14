from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func agReadSeal(');b=s.index('// agScan lists',a)
x=s[a:b]
# When pricing the already-sealed reserve baseline, the copied diagnostic
# parser does not need its temporary entry reservation. The original function
# stays intact outside this copy.
reserve='\tif cnt >= 64 && cnt <= 1<<16 {\n\t\tents = make([]agEnt, 0, int(cnt))\n\t}\n'
x=x.replace(reserve,'',1)
i=x.index('\tp = p[k:]')
j=x.index('\treturn ents, so + n + agTrailerLen, len(p) == 0')
header=x[:i].replace('func agReadSeal(f *os.File, seq uint64, size int64) (ents []agEnt, end int64, ok bool)', 'func ma2890DirectSeal(f *os.File, seq uint64, size int64) (int64,func(func(agEnt)),bool)').replace('return nil, 0, false','return 0, nil, false')
loop=x[i:j].replace('\tp = p[k:]','\tp = p[k:]',1)
loop=loop.replace('return nil, 0, false','return false')
loop=loop.replace('\t\tents = append(ents, e)','\t\tif accept!=nil{accept(e)}',1)
c=header+'''	parse:=func(p []byte,accept func(agEnt))bool{
'''+loop+'''		return len(p)==0
	}
	if !parse(p,nil){return 0,nil,false}
	return so+n+agTrailerLen,func(emit func(agEnt)){_ = parse(p,emit)},true
}

func ma2890OpenApply(x *agLog,path string,q uint64,direct bool)error{
	if direct{
		f,e:=os.Open(path);if e!=nil{return e}
		fi,e:=f.Stat();if e!=nil{f.Close();return e}
		var hd [agHeaderLen]byte
		if _,e=f.ReadAt(hd[:],0);e!=nil||!bytes.Equal(hd[:],agHeader(q)){
			f.Close()
			return fmt.Errorf("%w: %s header",errAG,filepath.Base(path))
		}
		g:=&agGroup{seq:q,f:f,size:fi.Size(),sealed:true}
		if end,walk,ok:=ma2890DirectSeal(f,q,g.size);ok {
			g.end=end
			x.groups[q]=g;x.last=q
			walk(func(e agEnt){x.apply(g, []agEnt{e})})
			return nil
		}
		f.Close()
	}
	g,e:=agOpenGroup(path,q);if e!=nil{return e}
	x.groups[q]=g;x.last=q
	fr:=g.ents;g.ents=nil
	x.apply(g,fr)
	if g.sealed{g.ents=nil}
	return nil
}

'''
assert 'ents = append' not in c
Path(sys.argv[2]).write_text(s[:b]+c+s[b:])
