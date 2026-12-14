from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
old='const groupSize = 16'
assert s.count(old)==1
s=s.replace(old,'const groupSize = 16\n width := max(1,min(groupSize,int(ma3225Width.Load())))')
old='chunk := candidates[:min(groupSize, len(candidates))]'
assert s.count(old)==1
s=s.replace(old,'chunk := candidates[:min(width, len(candidates))]')
old='var ma3221Group atomic.Bool'
assert s.count(old)==1
b.write_text(s.replace(old,old+'\nvar ma3225Width atomic.Int32'))
