from pathlib import Path
import subprocess,sys
generator,source,out = sys.argv[1:]
subprocess.run([sys.executable,generator,source,out,'all'],check=True)
p=Path(out)
s=p.read_text()
a=s.index('func repDXEncodeAt('); z=s.index('\n// Port source',a)
q=s[a:z]
x=q.index('\n\tmode := "all"'); y=q.index('\n\tst.Payload = int(payload.Size())',x)
q=q[:x]+q[y:]
q=q.replace('repDXSectionsReserved(w, true, presize)','repDXSectionsReserved(w, true, true)')
q=q.replace('\n\tstart := 0\n\tfor _, end := range cuts {','\n\tstart := 0\n\tvar streamScratch [repDXnumStream][]byte\n\tfor _, end := range cuts {')
a0=q.index('\n\t\tvar streams [repDXnumStream][]byte')
z0=q.index('\n\t\tfor readErr == nil',a0)
q=q[:a0]+'''
		streams := streamScratch
		for i := range streams { streams[i] = streams[i][:0] }'''+q[z0:]
a0=q.index('\n\t\tvar component []byte')
z0=q.index('\n\t\tif len(component) > 16<<20',a0)
q=q[:a0]+'''
		component, err := repDXPackComponentAt(payload,int64(start),end-start,&streams)
		if err != nil { return nil,err }
		for i, b := range streams {
			if cap(b) <= 64<<10 { streamScratch[i] = b[:0] } else { streamScratch[i] = nil }
		}'''+q[z0:]
assert 'mode' not in q or 'canonical automatic-prefix' in q
s=s[:a]+q+s[z:]
a=s.index('func (f *repDXFile) repDXSectionsReserved'); z=s.index('\n// Port source',a)
q=s[a:z];assert q.count('return out')==1
q=q.replace('return out','if len(out)==0 {return nil}\n\treturn out')
s=s[:a]+q+s[z:]
p.write_text(s)
