from pathlib import Path
p=Path("work/lr137_test.go")
s=p.read_text().replace('func TestLR137PageStability','func TestLR139ExactPages')
old="out.v4 = inf.Size()"
assert s.count(old)==1
s=s.replace(old,old+'''
	if outdir := os.Getenv("LR139_EXPORT"); outdir != "" {
		pagefile:=filepath.Join(outdir,label+".v4")
		blob:=make([]byte,inf.Size())
		if n,e:=g.f.ReadAt(blob,0);e!=nil||int64(n)!=inf.Size(){t.Fatal("exact generation read",n,e)}
		if e:=os.WriteFile(pagefile,blob,0600);e!=nil{t.Fatal(e)}
		f,e:=os.Create(filepath.Join(outdir,label+".tsv"))
		if e!=nil{t.Fatal(e)}
		for lane,d:=range []*nsDirectory{&g.meta.Obj,&g.meta.Hist}{
			for i,off:=range d.Off {
				size:=d.Len[i]
				fmt.Fprintf(f,"%d\\t%d\\t%d\\t%x\\n",lane,off,size,sha256.Sum256(blob[off:off+uint64(size)]))
			}
		}
		if e=f.Close();e!=nil{t.Fatal(e)}
	}''')
p.write_text(s)
