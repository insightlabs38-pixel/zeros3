from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1274/src/zeros3.go').read_text()
a=s.index('func buildRemoteReadIndex(')
b=s.index('// parseRemoteReadIndex',a)
g=s[a:b].replace('func buildRemoteReadIndex(f io.ReaderAt, size int64, id string, objectOffset int64) ([]byte, error) {','''func ma1279Build(snapshot []byte, id string, objectOffset int64, direct bool, full *[32]byte) ([]byte,error) {
 f:=bytes.NewReader(snapshot)
 size:=int64(len(snapshot))''',1)
a1=g.index('h := sha256.New()')
b1=g.index('\trawLog :=',a1)
g=g[:a1]+'''h := sha256.New()
 cut:=size-packFooterSize
 h.Write(snapshot[:cut])
 var prefix [32]byte
 h.Sum(prefix[:0])
 if prefix != bodySHA || hex.EncodeToString(prefix[:])!=id {
     return nil,fmt.Errorf("remote: pack %s does not hash to its id; nothing was published",id)
 }
 h.Write(snapshot[cut:])
 h.Sum(full[:0])
'''+g[b1:]
g=g.replace('if maxRaw > 0 && maxRaw <= maxPackedChunkBytes {','if !direct && maxRaw > 0 && maxRaw <= maxPackedChunkBytes {')
a1=g.index('buf = slices.Grow(buf[:0]')
b1=g.index('if sha256.Sum256(buf)',a1)
g=g[:a1]+'''if direct {
                off,n:=uint64(e.off),uint64(e.logical)
                if off>uint64(cut) || n>uint64(cut)-off {
                     return nil,fmt.Errorf("remote: pack %s raw record outside body",id)
                }
                buf=snapshot[off:off+n:off+n]
            } else {
                buf=slices.Grow(buf[:0],int(e.logical))[:e.logical]
                if _,err:=f.ReadAt(buf,int64(e.off));err!=nil{return nil,err}
            }
            '''+g[b1:]
t=(p.parent/'ma1274/src/ma1274_test.go').read_text().replace('ma1274','ma1279').replace('MA1274SnapshotBuilder','MA1279FusedSnapshotProof')
t=t.replace('"runtime"','"runtime"\n"encoding/hex"\n"encoding/binary"\n"slices"')
a1=t.index('type ma1279At')
b1=t.index('func TestMA1279',a1)
t=t[:a1]+g+'\n'+t[b1:]
t=t.replace('slot < 2','slot < 3').replace('(pair + slot) % 2','(pair + slot) % 3')
a1=t.index('logical, native :=')
b1=t.index('cpu, wall :=',a1)
t=t[:a1]+'''for _,p:=range files{
                for _,align:=range []int64{0,8193}{
                    var got [32]byte
                    var raw []byte
                    var e error
                    if mode==0 {
                        got=sha256.Sum256(p.snapshot)
                        raw,e=buildRemoteReadIndex(bytes.NewReader(p.snapshot),p.info.size,p.info.id,align)
                    } else {
                        raw,e=ma1279Build(p.snapshot,p.info.id,align,mode==2,&got)
                    }
                    mustOK(t,e)
                    out=append(out,raw,got[:])
                }
            }
            '''+t[b1:]
t=t.replace('if len(raw) == 0 {','if len(raw) == 0 || len(raw) == 32 {')
t=t.replace(' logical=%d native=%d','').replace(', captured, logical, native)',', captured)')
assert 'ma1279Build(p.snapshot' in t and 'sha256.Sum256(buf)' in t
(p/'src/ma1279_test.go').write_text(t)
