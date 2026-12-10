from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
old='type repPlainWin struct {'
assert s.count(old)==1;s=s.replace(old,old+'\n prefetchEnd int64 // verified requested plaintext end; zero keeps unbounded read-ahead')
old='end = min(p.size, max(to, hi+repPlainAhead))'
assert s.count(old)==1;s=s.replace(old,old+'''
			if p.prefetchEnd>0{
				end=min(end,max(to,p.prefetchEnd))
			}''')
a=s.index('func (z *zsSeek) readRange');b=s.index('func (z *zsSeek) block',a);z=s[a:b]
old='''				pw, err = c.plainWin(z.nTable, z.plain, tr)
				if err != nil {
					return err
				}'''
new=old+'''
				// Preserve batching inside the requested plaintext, including
				// all of the final touched block even when the output clips it.
				for j:=last-1;j>=i;j--{
					tail:=z.segs[j]
					if tail.block>=0{
						pw.prefetchEnd=tail.plain+int64(z.s.Frames[tail.frame].Blocks[tail.block].DecLen)
						break
					}
				}'''
assert z.count(old)==1;p.unlink();p.write_text(s[:a]+z.replace(old,new)+s[b:])
