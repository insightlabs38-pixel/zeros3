from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *rgGraph) chunkPrices(');b=s.index('func setBytes(',a);q=s[a:b]
old='var off int64'
assert q.count(old)==1
q=q.replace(old,'''var off int64
    type priorPrice struct {off int64; pos int}
    var seen map[authPiece]priorPrice
    reuse:=ma2182Mode.Load()!=0 && len(nd.obj.man.Chunks)>=8''')
old='out[k] = packPriceLen(data[off:off+c.Length]) + packRecordBytes'
assert q.count(old)==1
q=q.replace(old,'''part:=data[off:off+c.Length]
                key:=authPiece{sum,c.Length}
                if prev,ok:=seen[key];ok && bytes.Equal(part,data[prev.off:prev.off+c.Length]) {
                    ma2182Reused.Add(1)
                    out[k]=out[prev.pos]
                } else {
                    ma2182Compressed.Add(1)
                    out[k]=packPriceLen(part)+packRecordBytes
                    if reuse {
                        if seen==nil {seen=make(map[authPiece]priorPrice)}
                        seen[key]=priorPrice{off,k}
                    }
                }''')
p.write_text(s[:a]+q+s[b:]+'\nvar ma2182Mode atomic.Int32\nvar ma2182Reused,ma2182Compressed atomic.Int64\n')
