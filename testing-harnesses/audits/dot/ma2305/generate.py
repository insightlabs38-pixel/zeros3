from pathlib import Path
import sys
import subprocess

path=Path(sys.argv[1])
instrument=Path(__file__).resolve().parent.parent/'ma2294'/'generate.py'
subprocess.run([sys.executable,str(instrument),str(path)],check=True)
s=path.read_text()
s=s.replace('var ma2294Sparse atomic.Bool\nvar ma2294Slots atomic.Int64\n\n','''// coverSmallPackDict keeps the exact COVER score while using a bounded,
 // per-call table for small samples. The dense implementation still owns
 // larger tables and the native cold dictionary path.
''')
s=s.replace('func ma2294Cover(', 'func coverSmallPackDict(')
s=s.replace(' ma2294Slots.Add(int64(len(tab)))\n','')
a=s.index('cover:=coverPackDict')
b=s.index('\n\tif data == nil',a)
s=s[:a]+'''data:=coverSmallPackDict(sample(train,smallContextSample),smallContextBytes)'''+s[b:]
assert 'ma2294' not in s
path.write_text(s)
