from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3664/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
old=a.read_text()
i=s.index('var ma3664Mode')
j=s.index('type authPinBody struct',i)
o=old.index('type pieceSeq struct')
q=old.index('type authPinBody struct',o)
s=s[:i]+old[o:q]+s[j:]
s=s.replace('ma3664Mode&1!=0 && r.literalEnd!=0','r.literalEnd!=0',1)
s=s.replace('ma3664Mode&1!=0 && h[0]==0','h[0]==0 && ln>=xdPieceSize',1)
assert 'ma3664Mode' not in s
b.write_text(s)
