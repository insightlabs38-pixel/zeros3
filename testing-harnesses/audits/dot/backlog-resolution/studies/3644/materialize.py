import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text();assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13';out=s
changes=[('''\tsealed                 bool
}

// Port source: zeros3-z3/idxref/sorted_spool.go''','''\tsealed                 bool
    keyOnly bool // internal CLR external sort; no persisted format
}

// Port source: zeros3-z3/idxref/sorted_spool.go'''),('''\tif _, e = s.w.Write(s.mem); e != nil {
		return e
	}
	s.mem = nil
	return s.flushRun()''','''\tif _, e = s.w.Write(s.mem); e != nil {
		return e
	}
    if s.keyOnly {s.chunkSize=int64(len(s.mem))}
	s.mem = nil
	return s.flushRun()'''),('''	run, e := os.CreateTemp(filepath.Dir(s.f.Name()), "zeros3-ref-run-*")''','''    if s.keyOnly {return s.flushKeyRun()}
	run, e := os.CreateTemp(filepath.Dir(s.f.Name()), "zeros3-ref-run-*")'''),('''	ref repIXsortRef
}

// Port source: zeros3-z3/idxref/sorted_spool.go
func (c *repIXrunCursor) next() error {
	var h [30]byte''','''	ref repIXsortRef
    keyWidth byte
}

// Port source: zeros3-z3/idxref/sorted_spool.go
func (c *repIXrunCursor) next() error {
    if c.keyWidth!=0{return c.nextKey()}
	var h [30]byte'''),('''		cursors = append(cursors, c)
		if e = c.next(); e != nil {''','''		cursors = append(cursors, c)
        if s.keyOnly {width,err:=c.r.ReadByte();if err!=nil{return err};if width!=22&&width!=38{return repIXbad("sorted reference key width")};c.keyWidth=width}
		if e = c.next(); e != nil {'''),('''		if _, e := io.ReadFull(c.r, buf); e != nil {
			return e
		}
		if e := dst.Append(x.pos, x.stream, x.class, buf);''','''        if s.keyOnly {
            if x.dataOff<0||x.dataOff>s.chunkSize||int64(x.n)>s.chunkSize-x.dataOff{return repIXbad("sorted reference payload range")}
            n,e:=s.f.ReadAt(buf,x.dataOff);if e!=nil&&e!=io.EOF{return e};if n!=len(buf){return io.ErrUnexpectedEOF}
        }else if _, e := io.ReadFull(c.r, buf); e != nil {
			return e
		}
		if e := dst.Append(x.pos, x.stream, x.class, buf);'''),('''	sorted, err := repIXNewSortedRefSpool(cfg.TempDir, maxReferences, 256<<20)
	if err != nil {
		return nil, err
	}
	defer sorted.Close()''','''	sorted, err := repIXNewSortedRefSpool(cfg.TempDir, maxReferences, 256<<20)
	if err != nil {
		return nil, err
	}
    sorted.keyOnly=true
	defer sorted.Close()''')]
for a,b in changes:assert out.count(a)==1,a;out=out.replace(a,b)
out+='\n'+pathlib.Path('studies/3644/key.go.txt').read_text();gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';out=subprocess.check_output([gofmt],input=out,text=True);pathlib.Path('studies/3644/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),'a/zeros3.go','b/zeros3.go')))
a=s.index('func repCLEncodeAt(');# exact function ends at next port source annotation
b=s.index('// Port source:',a+1);old=s[a:b];assert 'sorted.CopySorted' in old and 'return ' in old;old=old.replace('func repCLEncodeAt(', 'func stockCLEncode3644(');# use stock source imports as needed, identified from function
pathlib.Path('studies/3644/stock_oracle_test.go').write_text(subprocess.check_output([gofmt],input='package main\nimport("encoding/binary";"fmt";"io";"sort")\n'+old,text=True))
