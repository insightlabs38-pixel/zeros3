from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index('func parseSQLiteNode(');j=s.index('\n}',i)+2;f=s[i:j]+'\n'
f=f.replace('func parseSQLiteNode(nb []byte, want int64)','func parseSQLiteScopedNode(nb []byte,want,lo,hi int64)')
f=f.replace('out := make([]sqliteEntry, 0, want)','if lo<0||hi<lo||hi>want{return nil,repCorrupt("SQLite scope")}\n\tout:=make([]sqliteEntry,0,hi-lo)')
f=f.replace('for int64(len(out)) < want {','for idx:=int64(0);idx<want;idx++ {').replace('len(out), want','idx, want')
f=f.replace('copy(e.id[:], nb[pos:])','if idx>=lo&&idx<hi {\n\t\t\tcopy(e.id[:],nb[pos:]);out=append(out,e)\n\t\t}').replace('\n\t\tout = append(out, e)','')
a=s.index('func sqliteReadRange(');b=s.index('\n// encodeSQLite',a)
r=s[a:b].replace('func sqliteReadRange(', 'func sqliteScopedRange(')
x=r.index('\t\tents, err := rc.loadNode(c, k)');y=r.index('\n\t\tfor ; pg',x)
r=r[:x]+'''		start:=pg
		base:=k*int64(rc.fanout)
		last:=min((end-1)/ps,rc.pages-1,base+int64(rc.fanout)-1)
		var ents []sqliteEntry
		var err error
		if (last-start+1)*2<rc.pagesIn(k) {
			nb,e:=c.get(rc.nodes[k]);if e!=nil{return e}
			ents,err=parseSQLiteScopedNode(nb,rc.pagesIn(k),start-base,last-base+1)
		}else{
			var all []sqliteEntry
			all,err=rc.loadNode(c,k)
			if err==nil{ents=all[start-base:last-base+1]}
		}
		if err!=nil{return err}
		c.prefetch(entryIDs(ents))'''+r[y:]
r=r.replace('ents[pg-k*int64(rc.fanout)]','ents[pg-start]')
q.write_text(s[:b]+'\n'+f+'\n'+r+s[b:])
