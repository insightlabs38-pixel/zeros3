from pathlib import Path
import subprocess,sys,tempfile
p,q,scoped,clipped=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4380-") as d:
 a,b=Path(d)/"a.go",Path(d)/"b.go"
 for gen,out in ((scoped,a),(clipped,b)):
  subprocess.run([sys.executable,str(gen),str(p),str(out)],check=True)
 v=a.read_text();s=b.read_text()
i=v.index('func parseSQLiteScopedNode(');j=v.index('\n}',i)+3
helper=v[i:j]
a=s.index('func sqliteReadRange(');b=s.index('\n// encodeSQLite',a);f=s[a:b]
i=f.index('\t\tents, err := rc.loadNode(c, k)');j=f.index('\n\t\tfor ; pg',i)
f=f[:i]+'''		start:=pg
		base:=k*int64(rc.fanout)
		last:=min((end-1)/ps,rc.pages-1,base+int64(rc.fanout)-1)
		var ents []sqliteEntry
		var nodeErr error
		if (last-start+1)*2<rc.pagesIn(k) {
			nb,e:=c.get(rc.nodes[k])
			if e!=nil{return e}
			ents,nodeErr=parseSQLiteScopedNode(nb,rc.pagesIn(k),start-base,last-base+1)
		}else{
			var all []sqliteEntry
			all,nodeErr=rc.loadNode(c,k)
			if nodeErr==nil{ents=all[start-base:last-base+1]}
		}
		if nodeErr!=nil{return nodeErr}
		c.prefetch(entryIDs(ents))'''+f[j:]
x='ents[pg-k*int64(rc.fanout)]';assert f.count(x)==1
f=f.replace(x,'ents[pg-start]')
q.write_text(s[:a]+helper+'\n'+f+s[b:])
