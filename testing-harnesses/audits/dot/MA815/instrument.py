from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('type repPlainWin struct {','var ma815Mode int\n\ntype repPlainWin struct {\n prefetchEnd int64')
rep('end = min(p.size, max(to, hi+repPlainAhead))','''end = min(p.size, max(to, hi+repPlainAhead))
			if p.prefetchEnd>0{end=min(end,max(to,p.prefetchEnd))}''')
a=s.index('func (z *zsSeek) readRange');b=s.index('func (z *zsSeek) block',a);code=s[a:b]
old='''				pw, err = c.plainWin(z.nTable, z.plain, tr)
				if err != nil {
					return err
				}'''
assert code.count(old)==1
code=code.replace(old,'''				pw, err = c.plainWin(z.nTable, z.plain, tr)
				if err != nil {
					return err
				}
				if ma815Mode==1{
					for j:=min(last,len(z.segs))-1;j>=i;j--{
						tail:=z.segs[j]
						if tail.block>=0{
							pw.prefetchEnd=tail.plain+int64(z.s.Frames[tail.frame].Blocks[tail.block].DecLen)
							break
						}
					}
				}
				if ma815Mode==2{pw.narrow=true}''')
p.unlink();p.write_text(s[:a]+code+s[b:])
