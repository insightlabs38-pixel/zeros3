from pathlib import Path
p=Path(__file__).parent
s=Path('/tmp/zs-base207/zeros3.go').read_text()
a=s.index('func (e *pdEncoder) find(')
b=s.index('var pdFixedLL',a)
f=s[a:b].replace('func (e *pdEncoder)', 'func (e *tracePD1807)')
f=f.replace('if e.ctx != nil && best < nice {\n\t\tfor c, n := e.ctx.head[h], e.P.dictChain; c > 0 && n > 0; n-- {', '''if e.ctx != nil && best < nice {
        c, n := e.ctx.head[h], e.P.dictChain
        for ; c > 0 && n > 0; n-- {
            e.examined++''')
old='''\t\t\tc = e.ctx.prev[q]
\t\t}
\t}
\tif dist == 0'''
new='''            c = e.ctx.prev[q]
        }
        if n == 0 && c > 0 && best < nice {
            e.exhausted++
            if best < 24 { e.streak++ } else { e.streak = 0 }
            if e.extra > 0 && e.streak >= 2 && maxLen >= 6 {
                e.triggered++
                for k:=0; k < e.extra && c > 0; k++ {
                    q:=int(c-1)
                    if p-q > pdMaxDist { break }
                    e.extraExamined++
                    if q+6 <= len(buf) && bytes.Equal(buf[q:q+6], tgt[:6]) && buf[q+best] == tgt[best] {
                         if l:=pdMatchLen(buf[q:], tgt); l > best {
                              best,dist=l,p-q
                              e.improved++
                              if l>=nice { break }
                         }
                    }
                    c=e.ctx.prev[q]
                }
            }
        } else { e.streak=0 }
    } else { e.streak=0 }
    if dist>0 {
       e.matches++
       e.lenHist[bits.Len(uint(best))]++
       e.distHist[bits.Len(uint(dist))]++
    }
    if dist == 0'''
assert old in f
f=f.replace(old,new)
f=f.replace('if l >= nice {\n\t\t\t\t\treturn best, dist','if l >= nice {\n                    e.streak=0; e.matches++; e.lenHist[bits.Len(uint(best))]++; e.distHist[bits.Len(uint(dist))]++\n\t\t\t\t\treturn best, dist')
header='''package main
import ("bytes"; "compress/flate"; "crypto/sha256"; "fmt"; "io"; "math/bits"; "os"; "path/filepath"; "slices"; "testing"; "time"; "compress/gzip")
type tracePD1807 struct {
    pdEncoder
    extra,streak,examined,exhausted,triggered,extraExamined,improved,matches int
    lenHist,distHist [32]int
}
'''
test=(p/'test-body.txt').read_text()
(p/'regression_test.go').write_text(header+f+test)
