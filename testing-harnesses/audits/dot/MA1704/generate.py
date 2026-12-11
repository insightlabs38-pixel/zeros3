from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1703/generate.py",str(p)],check=True)
s=p.read_text()
o='''					b:=make([]reachStep,block)
					copy(b,small[:])
					blocks=append(blocks,b)
				}else if n%block==0'''
n='''					size:=block
					if ma1704Tiered{size=128}
					b:=make([]reachStep,size)
					copy(b,small[:])
					blocks=append(blocks,b)
				}else if ma1704Tiered && n==128 {
					b:=make([]reachStep,block)
					copy(b,blocks[0])
					blocks[0]=b
				}else if n%block==0'''
assert s.count(o)==1
s=s.replace(o,n).replace('var ma1703Adaptive bool','var ma1703Adaptive bool\nvar ma1704Tiered bool')
p.write_text(s)
