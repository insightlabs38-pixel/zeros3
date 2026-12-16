from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index('func sqliteReadRange(');j=s.index('\n// encodeSQLite',i)
f=s[i:j].replace('func sqliteReadRange(c *repCall, off, n int64, w io.Writer)', 'func sqliteTrialRange(c *repCall, off,n int64,w io.Writer,mode int)')
a=f.index('\t\tc.prefetch(entryIDs');b=f.index('\n\t\tfor ; pg',a)
x=f[a:b];f=f[:a]+'''		window:=ents[pg-k*int64(rc.fanout):last-k*int64(rc.fanout)+1]
		if mode&1==0 {
'''+x+'''
		} else if p,ok:=c.env.Src.(repPrefetcher);ok&&len(window)>1{
			p.Prefetch(entryIDs(window))
		}'''+f[b:]
a=f.index('\t\t\tdata, err := rc.page');b=f.index('\n\t\t\tpos = pg',a)
f=f[:a]+'''			lo := pos-pg*ps
			hi := min(ps,end-pg*ps)
			e:=ents[pg-k*int64(rc.fanout)]
			var data []byte
			if mode&2!=0 && e.split && lo>=4 {
				body,err:=c.getAny(e.id)
				if err!=nil{return err}
				if pg==0 || len(body)!=rc.pageSize-4{return repCorrupt("SQLite split page component %d bytes",len(body))}
				head:=pg+2+e.delta
				if head<0 || head>1<<32-1{return repCorrupt("SQLite page %d head %d out of range",pg,head)}
				data=body[lo-4:hi-4]
			}else{
				page,err:=rc.page(c,e,pg)
				if err!=nil{return err}
				data=page[lo:hi]
			}
			if _,err:=w.Write(data);err!=nil{return err}'''+f[b:]
q.write_text(s[:j]+'\n'+f+s[j:])
