from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index('func (rc *sqliteRecipe) page(');j=s.index('\nfunc entryIDs',i);f=s[i:j]
x='func (rc *sqliteRecipe) page(c *repCall, e sqliteEntry, idx int64) ([]byte, error) {'
assert f.count(x)==1
f=f.replace(x,x+'''
	return rc.pageSlice(c,e,idx,0,int64(rc.pageSize))
}

func (rc *sqliteRecipe) pageSlice(c *repCall,e sqliteEntry,idx,lo,hi int64)([]byte,error){''')
assert f.count('return body, nil')==1
f=f.replace('return body, nil','return body[lo:hi], nil')
x='\tout := make([]byte, 0, rc.pageSize)'
assert f.count(x)==1
f=f.replace(x,'''	// The original prefix must still be validated even when the
	// HTTP range begins after it. In that case the verified body
	// already owns exactly the bytes needed by this write.
	if lo>=4{return body[lo-4:hi-4],nil}
'''+x)
f=f.replace('return append(out, body...), nil','out=append(out,body...)\n\treturn out[lo:hi],nil')
s=s[:i]+f+s[j:]
i=s.index('func sqliteReadRange(');j=s.index('\n// encodeSQLite',i);f=s[i:j]
x='''			data, err := rc.page(c, ents[pg-k*int64(rc.fanout)], pg)
			if err != nil {
				return err
			}
			lo := pos - pg*ps
			hi := min(ps, end-pg*ps)
			if _, err := w.Write(data[lo:hi]); err != nil {'''
assert f.count(x)==1
f=f.replace(x,'''			lo := pos-pg*ps
			hi := min(ps,end-pg*ps)
			data,err:=rc.pageSlice(c,ents[pg-k*int64(rc.fanout)],pg,lo,hi)
			if err!=nil{return err}
			if _,err:=w.Write(data);err!=nil{''')
q.write_text(s[:i]+f+s[j:])
