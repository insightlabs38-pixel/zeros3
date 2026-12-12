from pathlib import Path
import runpy,sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index("func (c *remoteDiskCache) evictTo(")
a=s.index('\t\tif victim == "" {',i);b=s.index('\n\t\tf := c.files[victim]',a)
old=s[a:b]
assert old.count('os.ReadDir(c.dir)')==1
old=old.replace('ents, _ := os.ReadDir(c.dir)','ma2044Scans.Add(1)\n\t\t\tents, _ := os.ReadDir(c.dir)')
runpy.run_path("ma2040/generate.py");s=p.read_text()
x=s.index('func (c *remoteDiskCache) evictTo(')
i=s.index('        if victim=="" {',x);j=s.index('\n\t\tf := c.files[victim]',i)
s=s[:i]+'''        if ma2044Batch.Load(){
''' + s[i:j] + """
        }else{
""" + old + """
        }""" + s[j:]
a='func(c *remoteDiskCache)evictUntrackedBatch(keep string,target int64)bool{'
assert s.count(a)==1
s=s.replace(a,'var ma2044Batch atomic.Bool\nvar ma2044Scans atomic.Int64\n\n'+a+'\n ma2044Scans.Add(1)',1)
p.write_text(s)
