from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3198/build-test.py'),str(a),str(b),str(c)],check=True)
s=c.read_text()
changes={
 'TestMA3198PackedTinyWarmGraphs':'TestMA3199PackedAllWarmGraphs',
 'MA3198_RESULT':'MA3199_RESULT',
 'MA3198 exact shadow graphs=54 tiny_frames=':'MA3199 exact shadow graphs=54 packed_frames=',
 'length>512':'length>rgPlanCacheEntry',
 "if len(n)!=65||(n[0]!='D'&&n[0]!='E'){continue}":"if len(n)!=65{continue}",
 'if len(b)>512{continue}':'if len(b)>rgPlanCacheEntry{t.Fatal("unbounded stored frame")}',
 'if len(entries)<30':'if len(entries)<120',
 'actual shadow tiny frames':'actual shadow full cache frames',
}
for a,b in changes.items():
 assert s.count(a)==1,a
 s=s.replace(a,b)
c.write_text(s)
