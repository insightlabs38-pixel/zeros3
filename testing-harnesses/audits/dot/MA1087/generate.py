from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func hcBrotliz3_decode(')
b=s.index('\nvar (\n\thcBrotliz3ErrUnsupported',a)
q=s[a:b]
o='''	r := &hcBrotliz3_bitReader{b: src}'''
assert q.count(o)==1
q=q.replace(o,o+'\n ma1087:=ma1087Mode.Load()',1)
o='''			for i := 0; i < mlen && !r.bad; i++ {
				out = append(out, byte(r.bits(8)))
			}'''
assert q.count(o)==1
q=q.replace(o,'''            if ma1087&4!=0&&!r.bad&&mlen<=int(r.nacc>>3)+len(r.b)-r.pos {
                n:=min(mlen,int(r.nacc>>3))
                for i:=0;i<n;i++{out=append(out,byte(r.acc));r.acc>>=8;r.nacc-=8}
                left:=mlen-n
                if left>0{out=append(out,r.b[r.pos:r.pos+left]...);r.pos+=left}
            }else{'''+o+'''
            }''',1)
o='''		end := len(out) + mlen'''
assert q.count(o)==1
q=q.replace(o,'''        if ma1087&1!=0&&mlen>=1024&&mlen<=1<<20&&cap(out)-len(out)<mlen {
            out=slices.Grow(out,mlen)
        }
'''+o,1)
o='''				for i := 0; i < cp; i++ {
					out = append(out, out[len(out)-dist])
				}'''
assert q.count(o)==1
q=q.replace(o,'''                if ma1087&2!=0&&dist>0&&cp>=8 {
                    at:=len(out)
                    n:=min(dist,cp)
                    out=append(out,out[at-dist:at-dist+n]...)
                    for done:=n;done<cp;{
                      k:=min(done,cp-done)
                      out=append(out,out[at:at+k]...);done+=k
                    }
                }else{'''+o+'''
                }''',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
