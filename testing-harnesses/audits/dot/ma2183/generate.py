from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *rgGraph) chunkPrices(');b=s.index('func setBytes(',a);q=s[a:b]
old='var seen map[authPiece]priorPrice'
assert q.count(old)==1
q=q.replace(old,'''var seen map[authPiece]priorPrice
    type hotEntry struct { key authPiece; prior priorPrice; valid bool }
    var table [32]hotEntry
    mode:=ma2182Mode.Load()''')
old='''if prev,ok:=seen[key];ok && bytes.Equal(part,data[prev.off:prev.off+c.Length]) {
                    ma2182Reused.Add(1)
                    out[k]=out[prev.pos]
                } else {
                    ma2182Compressed.Add(1)
                    out[k]=packPriceLen(part)+packRecordBytes
                    if reuse {
                        if seen==nil {seen=make(map[authPiece]priorPrice)}
                        seen[key]=priorPrice{off,k}
                    }
                }'''
assert q.count(old)==1
q=q.replace(old,'''var prev priorPrice
                var hit bool
                var slot int
                if reuse {
                    if mode==1 {
                        prev,hit=seen[key]
                    } else {
                        mask:=31
                        if mode==2 {mask=3}
                        if mode==3 {mask=15}
                        if mode==5 {mask=0}
                        slot=int(sum[0])&mask
                        v:=table[slot]
                        hit,prev=v.valid && v.key==key,v.prior
                    }
                }
                if hit && bytes.Equal(part,data[prev.off:prev.off+c.Length]) {
                    ma2182Reused.Add(1)
                    out[k]=out[prev.pos]
                } else {
                    ma2182Compressed.Add(1)
                    out[k]=packPriceLen(part)+packRecordBytes
                    if reuse {
                        if mode==1 {
                            if seen==nil {seen=make(map[authPiece]priorPrice)}
                            seen[key]=priorPrice{off,k}
                        } else {
                            table[slot]=hotEntry{key,priorPrice{off,k},true}
                        }
                    }
                }''')
p.write_text(s[:a]+q+s[b:])
