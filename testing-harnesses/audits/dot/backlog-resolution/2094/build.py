from pathlib import Path
import subprocess,tempfile
d=Path(__file__).parent;p=Path('/tmp/zs-base219/zeros3.go');a=p.read_text();s=a
# Materialize exact independent 2088 source once as generator input only,
# then emit an alternative patch directly against stock DF219.
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(a)
 subprocess.run(['patch','--fuzz=0','-p1','-i','/tmp/zs-resume/studies/2088/native.patch'],cwd=td,check=True,stdout=subprocess.DEVNULL)
 s=q.read_text()
start=s.index('func cpIndexTarStream(');end=s.index('// cpIndexLines',start)
pure=s[start:end]
(d/'stock_oracle_test.go').write_text('package main\nimport("archive/tar";"crypto/sha256";"cmp";"fmt";"io";"slices";"strings")\n'+pure.replace('func cpIndexTarStream(', 'func pureCPIndexTar2094(',1))
def rep(x,y):
 global s
 assert s.count(x)==1,(s.count(x),x[:180])
 s=s.replace(x,y,1)
rep('''	buf := make([]byte, 32<<10)
	ordered := true
	start := func() { h.Reset(); h.Write([]byte(corpusSampleV)); ordered = true }''','''	buf := make([]byte, 32<<10)
	// Retain a bounded set of complete small parts until the sample's
	// ordering is known. Ordinary ordered and small unordered groups
	// can both use a single source pass; large groups remain bounded.
	const retainCap = 512 << 10
	type retainedPart struct { off int64; lo, n int }
	var kept []byte
	var retained []retainedPart
	ordered := true
	start := func() { h.Reset(); h.Write([]byte(corpusSampleV)); ordered = true }''')
rep('''				n, err := io.CopyBuffer(h, io.NewSectionReader(rd, p.off, p.n), buf)
				if err != nil || n != p.n {
					return fmt.Errorf("%s: sample %s: %w", it.Path, cur.key, cmp.Or(err, io.ErrUnexpectedEOF))
				}''','''				if k := slices.IndexFunc(retained, func(x retainedPart) bool { return x.off == p.off }); k >= 0 {
					x := retained[k]
					h.Write(kept[x.lo:x.lo+x.n])
				} else {
					n, err := io.CopyBuffer(h, io.NewSectionReader(rd, p.off, p.n), buf)
					if err != nil || n != p.n {
						return fmt.Errorf("%s: sample %s: %w", it.Path, cur.key, cmp.Or(err, io.ErrUnexpectedEOF))
					}
				}''')
rep('''		if cur == nil {
			cur = &cpRec{key: key, at: it.Path}
			start()
		}''','''		if cur == nil {
			cur = &cpRec{key: key, at: it.Path}
			kept, retained = kept[:0], retained[:0]
			start()
		}''')
rep('''		n, err := io.CopyBuffer(dest, tr, buf)
		if err != nil || n != th.Size {
			return nil, cpErr("%s: %s: %v", it.Path, th.Name, cmp.Or(err, io.ErrUnexpectedEOF))
		}''','''		var n int64
		if th.Size <= int64(retainCap-len(kept)) {
			lo, end := len(kept), len(kept)+int(th.Size)
			if end > cap(kept) {
				next := make([]byte, len(kept), min(retainCap, max(end, 2*cap(kept), 32<<10)))
				copy(next, kept); kept = next
			}
			kept = kept[:end]
			var got int
			got, err = io.ReadFull(tr, kept[lo:end])
			n = int64(got)
			if err == nil {
				_, err = dest.Write(kept[lo:end])
				retained = append(retained, retainedPart{at,lo,int(th.Size)})
			}
		} else {
			n, err = io.CopyBuffer(dest, tr, buf)
		}
		if err != nil || n != th.Size {
			return nil, cpErr("%s: %s: %v", it.Path, th.Name, cmp.Or(err, io.ErrUnexpectedEOF))
		}''')
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(s);subprocess.run(['gofmt','-w',str(q)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(p),str(q)],capture_output=True)
 assert a.returncode==1;(d/'native.patch').write_bytes(a.stdout)
subprocess.run(['gofmt','-w',str(d/'stock_oracle_test.go')],check=True)
