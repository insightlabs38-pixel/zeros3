from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('func (s *Store) writeSealSegment(')
b=s.index('\nfunc ',a+1);q=s[a:b]
def x(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
x('if _, err := tmp.Write(h.Sum(nil)); err != nil {','''trailer:=h.Sum(nil)
 if _, err := tmp.Write(trailer); err != nil {''')
x('''hf := sha256.New()
	if n, err := io.Copy(hf, io.NewSectionReader(tmp, 0, m.Size)); err != nil || n != m.Size {
		return m, cmp.Or(err, io.ErrUnexpectedEOF)
	}
	copy(m.SHA[:], hf.Sum(nil))''','''mode:=ma2120Mode.Load()
 if mode&1!=0 {
    // The independent staged-file verifier below still re-reads
    // and checks the entire output, including the stored trailer.
    h.Write(trailer)
    h.Sum(m.SHA[:0])
 } else {
    hf := sha256.New()
    if n, err := io.Copy(hf, io.NewSectionReader(tmp, 0, m.Size)); err != nil || n != m.Size {
        return m, cmp.Or(err, io.ErrUnexpectedEOF)
    }
    copy(m.SHA[:], hf.Sum(nil))
 }''')
x('if err := ref.verify(make([]byte, 1<<20)); err != nil {','''bufferBytes:=int64(1<<20)
 if mode&2!=0{bufferBytes=min(bufferBytes,m.Size-32)}
 if err := ref.verify(make([]byte, max(1,bufferBytes))); err != nil {''')
p.write_text(s[:a]+'var ma2120Mode atomic.Int32\n\n'+q+s[b:])
