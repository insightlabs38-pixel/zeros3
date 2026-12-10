from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('type repPlainWin struct {','var ma824Mode int\nvar ma824Trace []string\nvar ma824Observe bool\n\ntype repPlainWin struct {\n prefetchEnd int64')
rep('end = min(p.size, max(to, hi+repPlainAhead))','''end = min(p.size, max(to, hi+repPlainAhead))
			if p.prefetchEnd>0{end=min(end,max(to,p.prefetchEnd,hi+ma824Floor()))}''')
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
				if ma824Mode!=0{
					for j:=min(last,len(z.segs))-1;j>=i;j--{
						tail:=z.segs[j]
						if tail.block>=0{
							pw.prefetchEnd=tail.plain+int64(z.s.Frames[tail.frame].Blocks[tail.block].DecLen)
							break
						}
					}
				}''')
s=s[:a]+code+s[b:]
needle="		if p.body != nil {"
a=s.index("func (p *repPlainWin) at(");b=s.index("type repAppendWriter",a)
code=s[a:b]
assert code.count(needle)==1
code=code.replace(needle,"""        if ma824Observe{
            ma824Trace=append(ma824Trace,fmt.Sprintf("body=%t request=%d:%d oldEnd=%d fetchEnd=%d",p.body!=nil,from,to,hi,end))
        }
        """+needle)
s=s[:a]+code+s[b:]+"""
func ma824Floor()int64{
 switch ma824Mode{case 2:return 64<<10;case 3:return 128<<10;default:return 0}
}
"""
p.unlink();p.write_text(s)
