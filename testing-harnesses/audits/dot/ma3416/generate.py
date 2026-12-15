from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/"ma3412/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
p='var ma3412UnitTrial atomic.Int32\n\n'
assert s.count(p)==1;s=s.replace(p,'')
p='''	mode:=ma3412UnitTrial.Load()
	total := 0
	for _, i := range units {
        n:=int(entries[i].stored)
        if mode&1!=0{n=max(0,n-txnFixedBytes)}
		total += n
	}'''
assert s.count(p)==1
s=s.replace(p,'''	total := 0
	for _, i := range units {
		total += max(0, int(entries[i].stored)-txnFixedBytes)
	}''')
i=s.index('            slice:=win[int64(e.off)-lo:')
j=s.index('\n\t\t}',i)
s=s[:i]+'''            // Verify the complete encoded record in the read window. Only
            // the authenticated tail and frames outlive that window.
            slice:=win[int64(e.off)-lo:int64(e.off)-lo+int64(e.stored)]
            if u,ok:=ma3412DecodeTxnUnitMAC(mac,tag,slice,&digest);ok{
                start:=len(arena)
                arena=append(arena,u.tail...)
                pivot:=len(arena)
                arena=append(arena,u.frames...)
                end:=len(arena)
                u.tail,u.frames=arena[start:pivot:pivot],arena[pivot:end:end]
                out=append(out,u)
            }'''+s[j:]
s=s.replace('ma3412DecodeTxnUnitMAC','decodeTxnUnitMACWithScratch')
assert 'ma3412' not in s and 'mode&' not in s[s.index('func readTxnUnits('):s.index('// txnReadGap and txnReadWindow')]
b.write_text(s)
