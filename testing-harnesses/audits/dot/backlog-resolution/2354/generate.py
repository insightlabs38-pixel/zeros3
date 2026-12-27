from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index("func (c *streamStateClient) merge(");j=s.index("\n}",i)+2
f=s[i:j]
f=f.replace("gen uint64) (stateRun, error)", "gen uint64, observe func()) (stateRun, error)",1)
key="\tnext := func(s *src)"
assert key in f
f=f.replace(key,"\tif observe!=nil{observe()}\n"+key,1)
stock=f.replace("func (c *streamStateClient) merge(","func (c *streamStateClient) mergeStock2354(",1)
alt=f.replace("func (c *streamStateClient) merge(","func (c *streamStateClient) mergeSpool2354(",1).replace("gen uint64, observe func()","gen uint64, dir string, span int64, observe func()",1)
alt=alt.replace("data []byte","file *os.File",1)
old="""ix, b, err := c.whole(ctx, r)
		if err != nil {
			return stateRun{}, err
		}
		srcs[i] = &src{data: b, ix: ix, bi: -1}"""
new="""ix, spool, err := spoolState2354(ctx,c,r,dir,span)
		if err != nil { return stateRun{},err }
		defer func(){name:=spool.Name();spool.Close();os.Remove(name)}()
		srcs[i] = &src{file:spool, ix:ix,bi:-1}"""
assert old in alt
alt=alt.replace(old,new,1)
old="""s.ents, s.at = s.ents[:0], 0
			if err := stateBlockEntries(s.data[r.off:r.off+r.size],"""
new="""clear(s.ents);s.ents, s.at = s.ents[:0], 0
			data:=make([]byte,r.size);if n,e:=s.file.ReadAt(data,r.off);e!=nil||int64(n)!=r.size||sha256.Sum256(data)!=r.sum{return nil,nil,errStateRun}
			if err := stateBlockEntries(data,"""
assert old in alt
alt=alt.replace(old,new,1)
Path(sys.argv[2]).write_text('package main\nimport("bytes";"context";"os";"crypto/sha256")\n'+stock+'\n'+alt+'\n')
