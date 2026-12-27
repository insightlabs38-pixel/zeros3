from pathlib import Path
import subprocess,tempfile
d=Path(__file__).parent;p=Path('/tmp/zs-base219/zeros3.go');a=p.read_text();s=a
old='''	h := sha256.New()
	for _, e := range ext {
		fmt.Fprintf(h, "%d %d %d %d %x %x|", e.end, e.n, e.flags, e.off, e.sum, e.data)
		if e.weave != nil {
			for _, w := range e.weave.src {
				fmt.Fprintf(h, "w%x %d %d %d|", w.sum, w.clen, w.off, w.n)
			}
		}
	}
	return "t" + hex.EncodeToString(h.Sum(nil))[:40], nil'''
new='''	// This is a private file geometry identity, not a whole-body digest.
	// Use the same complete canonical extent row as the native tree,
	// including woven lanes, source lengths, and inline bytes.
	h := sha256.New()
	var frame [16]byte
	binary.LittleEndian.PutUint64(frame[:8], uint64(i.Size))
	h.Write(frame[:8])
	for _, e := range ext {
		b := e.encode()
		binary.LittleEndian.PutUint64(frame[:8], uint64(e.end))
		binary.LittleEndian.PutUint64(frame[8:], uint64(len(b)))
		h.Write(frame[:])
		h.Write(b)
	}
	return "t" + hex.EncodeToString(h.Sum(nil)), nil'''
assert s.count(old)==1;s=s.replace(old,new,1)
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(s);subprocess.run(['gofmt','-w',str(q)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(p),str(q)],capture_output=True)
 assert a.returncode==1;(d/'native.patch').write_bytes(a.stdout)
