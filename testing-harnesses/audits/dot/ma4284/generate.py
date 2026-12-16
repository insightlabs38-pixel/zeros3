from pathlib import Path
import subprocess, sys, tempfile
a,d,test,builder=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4284-narrow-') as tmp:
    p=Path(tmp)/'narrow.go'
    subprocess.run([sys.executable,str(builder),str(a),str(p),str(test)],check=True)
    s=p.read_text()
    x='if (z <= h || a >= h) && s.Total == h+int64(s.Page.Comp) {'
    assert s.count(x)==1
    s=s.replace(x,'''clippedCross := a < h && z > h && z-a < s.Total && z-a <= 256<<10
			if (z <= h || a >= h || clippedCross) && s.Total == h+int64(s.Page.Comp) {''')
    x='''part := s.Hdr
				if a >= h {'''
    assert s.count(x)==1
    s=s.replace(x,'''part := s.Hdr
				if clippedCross {
					part = make([]byte, z-a)
					at := copy(part, s.Hdr[a:])
					copy(part[at:], payload[:z-h])
					a, z = 0, int64(len(part))
				} else if a >= h {''')
    d.write_text(s)
    test.write_text(test.read_text().replace('ma4270Stock','ma4284Stock'))
