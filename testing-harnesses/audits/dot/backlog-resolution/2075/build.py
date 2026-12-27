from pathlib import Path
p=Path(__file__).parent
base=Path('/tmp/zs-resume/studies/2059/final/zeros3.go').read_text()
anchor='''case repKindModel:
		// DF110 (F32 M2c): a model base serves the sparse requests of a served range read;'''
assert base.count(anchor)==1
new='''case repKindGit:
        // Only sparse authority base reads avoid full materialization.
        // A checksum intersection still needs the incumbent full proof.
        if !b.c.sparse {
            b.noSeek=true
            return 0,false,nil
        }
        read,err:=repRangeCached(call,off,want)
        if err!=nil{return 0,true,err}
        if read==nil{return 0,false,nil}
        if err:=read(repAppendWriter{&buf});err!=nil{return 0,true,err}
    '''+anchor
(p/'working.go').write_text(base.replace(anchor,new))
