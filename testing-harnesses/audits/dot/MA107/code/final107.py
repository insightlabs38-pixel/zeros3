from pathlib import Path
import subprocess,sys
variants,fixed,src,dst=sys.argv[1:]
p=Path(dst); stage=p.with_name("intermediate.tmp")
subprocess.run([sys.executable,variants,src,str(stage),"one"],check=True)
s=stage.read_text()
old="func (c *repDXcur) repDXcachedByte() (byte,bool) {\n\tv:=c.b"
assert s.count(old)==1
s=s.replace(old,"func (c *repDXcur) repDXcachedByte() (byte,bool) {\n\tif c.err!=nil {return 0,false}\n\tv:=c.b")
s=s.replace('if c.err==nil && v.err==nil &&','if v.err==nil &&',1)
stage.write_text(s)
subprocess.run([sys.executable,fixed,str(stage),dst],check=True)
stage.unlink()
