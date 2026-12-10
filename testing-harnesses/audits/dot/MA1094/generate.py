from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func hcBrotliz3_decode(')
b=s.index('\nvar (\n\thcBrotliz3ErrUnsupported',a)
q=s[a:b]
o='''			for i := 0; i < mlen && !r.bad; i++ {
				out = append(out, byte(r.bits(8)))
			}'''
n='''            if !r.bad && mlen <= int(r.nacc>>3)+len(r.b)-r.pos {
                // After alignment, consume complete buffered bytes before the
                // contiguous span in the backing input.
                n := min(mlen,int(r.nacc>>3))
                for i:=0;i<n;i++ {
                    out=append(out,byte(r.acc))
                    r.acc>>=8
                    r.nacc-=8
                }
                if left:=mlen-n;left>0 {
                    out=append(out,r.b[r.pos:r.pos+left]...)
                    r.pos+=left
                }
            } else {
'''+o+'''
            }'''
assert q.count(o)==1
q=q.replace(o,n,1)
o='''		end := len(out) + mlen'''
assert q.count(o)==1
q=q.replace(o,'''        // The compressed block tables and the output bound already passed.
        // Cap speculative growth to ordinary block sizes.
        if mlen>=1024 && mlen<=1<<20 && cap(out)-len(out)<mlen {
            out=slices.Grow(out,mlen)
        }
'''+o,1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
