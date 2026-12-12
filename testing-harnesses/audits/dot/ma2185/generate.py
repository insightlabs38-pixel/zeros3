from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *rgGraph) chunkPrices(');b=s.index('func setBytes(',a);q=s[a:b]
old='var off int64'
assert q.count(old)==1
q=q.replace(old,'''var off int64
    // Missing repeated chunks often appear within one manifest. Keep a
    // bounded history for that pass, without a map or persistent cache.
    type priceHistoryEntry struct {
        key authPiece
        off int64
        index int
        valid bool
    }
    var history [16]priceHistoryEntry
    useHistory:=len(nd.obj.man.Chunks)>=8''')
old='out[k] = packPriceLen(data[off:off+c.Length]) + packRecordBytes'
assert q.count(old)==1
q=q.replace(old,'''part:=data[off:off+c.Length]
                if useHistory {
                    slot:=sum[0]&15
                    key:=authPiece{sum,c.Length}
                    prev:=history[slot]
                    if prev.valid && prev.key==key && bytes.Equal(part,data[prev.off:prev.off+c.Length]) {
                        out[k]=out[prev.index]
                    } else {
                        out[k]=packPriceLen(part)+packRecordBytes
                        history[slot]=priceHistoryEntry{key,off,k,true}
                    }
                } else {
                    out[k]=packPriceLen(part)+packRecordBytes
                }''')
p.write_text(s[:a]+q+s[b:])
