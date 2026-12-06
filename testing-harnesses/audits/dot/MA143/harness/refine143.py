#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) stageRecordsParallelH(")
b=s.index("\n// publishPack verifies",a)
x=s[a:b]
p=x.index("\tprepare := func(lo, hi int) []stagedRecord")
q=x.index("\n\ttype window struct",p)
x=x[:p]+'''	newComp := func() *packCompressor {
		if tmpl==nil {return nil}
		c, ok := stageCompressors.Get().(*packCompressor)
		if !ok {c=newPackCompressor()}
		c.blockLog, c.blk, c.preset, c.native = tmpl.blockLog, tmpl.blk, tmpl.preset, tmpl.native
		return c
	}
	releaseComp := func(c *packCompressor) {
		if c!=nil {
			c.blk,c.dfor,c.preset,c.native=nil,nil,false,false
			stageCompressors.Put(c)
		}
	}
	prepare := func(lo, hi int) []stagedRecord {
		out:=make([]stagedRecord,hi-lo)
		encode := func(r *stagedRecord,data []byte,err error,c *packCompressor) {
			r.logical,r.err=len(data),err
			if err!=nil {return}
			payload,codec:=c.encode(data)
			if codec!=packCodecRaw {payload=bytes.Clone(payload)}
			r.payload,r.codec=payload,codec
		}
		if readWithHandle==nil {
			// Preserve the original one-pointer worker state and avoid
			// checking for a source-pack handle on every loose record.
			parallelForState(hi-lo,workers,1,newComp,releaseComp,func(c *packCompressor,k int){
				data,e:=read(batch[lo+k].sum)
				encode(&out[k],data,e,c)
			})
		} else {
			parallelForState(hi-lo,workers,1,func() worker {
				return worker{comp:newComp(),handle:&packHandles{}}
			},func(w worker){
				w.handle.close()
				releaseComp(w.comp)
			},func(w worker,k int){
				data,e:=readWithHandle(batch[lo+k].sum,w.handle)
				encode(&out[k],data,e,w.comp)
			})
		}
		return out
	}
'''+x[q:]
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
