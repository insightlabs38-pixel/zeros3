from pathlib import Path
import subprocess,sys
owner,out=Path(sys.argv[1]),Path(sys.argv[2])
diagnostic=Path(__file__).resolve().parent.parent/'ma2745'/'diagnostic.py'
subprocess.run([sys.executable,str(diagnostic),str(owner),str(out)],check=True)
s=out.read_text()
for old,new in [
 ('var ma2745CompactBodies = os.Getenv("MA2745_MODE") == "compact"\n\n',''),
 ('compactBodies := ma2745CompactBodies && len(victims) > 1','compactBodies := len(victims) > 1'),
 ('\t\tfireTestHook("ma2745-before-copy")\n',''),
]:
 assert s.count(old)==1,old
 s=s.replace(old,new)
out.write_text(s)
