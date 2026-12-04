#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
l=a.index('func scanCanonicalChunks(');r=a.index('// parseServedManifest',l)
s=a[l:r]
s=s.replace('func scanCanonicalChunks(data []byte) (pre, post, sums []byte, ends []int64, ok bool) {','func lr18ScanDirect(dst []bundleChunkDesc, data []byte) (pre, post []byte, out []bundleChunkDesc, total int64, ok bool) {\n out = dst')
i=s.index('\n\t// Records are at least');j=s.index("\n\tif data[p] == ']'",i)
s=s[:i]+s[j:]
s=s.replace('return pre, data[p+1:], sums, ends, true','return pre, data[p+1:], out, total, true')
s=s.replace('if total > math.MaxInt64-n {','if n < 1 || n > cdcMaxChunkSize || len(out) >= maxBundleChunkOccurrences || total > math.MaxInt64-n {')
s=s.replace('sums, ends = append(sums, d[:]...), append(ends, total)','out = append(out,bundleChunkDesc{sha:d,length:uint32(n)})')
assert 'sums' not in s and 'ends' not in s
Path('lr18_direct.go').write_text('package main\n\nimport ("bytes";"encoding/json";"crypto/sha256";"encoding/binary";"math")\n\n'+s+'''
// Revalidate the complete canonical non-chunk representation before using
// a projected array. On any uncertainty, use the stock full parser.
func lr18DirectRows(out []bundleChunkDesc,v lr18Manifest)([]bundleChunkDesc,bool,error){
 pre,post,direct,total,ok:=lr18ScanDirect(out,v.raw)
 if !ok{return nil,false,nil}
 splice:=make([]byte,0,len(pre)+2+len(post))
 splice=append(append(append(splice,pre...),'[',']'),post...)
 var m manifestV1
 if e:=json.Unmarshal(splice,&m);e!=nil{return nil,false,nil}
 canonical,e:=json.Marshal(m)
 if e!=nil||!bytes.Equal(canonical,splice){return nil,false,nil}
 if e=lr18JSONRules(m,v.id);e!=nil{return nil,true,e}
 if total!=m.TotalLength{return nil,true,bundleErr("manifest %s: chunk lengths sum to %d, want total_length %d",v.id,total,m.TotalLength)}
 return direct,true,nil
}

func lr18Dispatch(out []bundleChunkDesc,v lr18Manifest)([]bundleChunkDesc,bool,error){
 bin:=bytes.HasPrefix(v.raw,[]byte(manifestBinMagic))
 // Avoid canonical setup on the small objects that lost in the isolated
 // benchmark, or on pretty-printed JSON that will need a stock fallback.
 if bin && len(v.raw)<512 || !bin && (len(v.raw)<8192 || v.raw[0]!='{' || v.raw[1]!='"'){
  x,e:=lr18Stock(out,v);return x,false,e
 }
 if sha256.Sum256(v.raw)!=v.want{return nil,false,bundleErr("manifest %s does not match its recorded sha256",v.id)}
 if !bin{
  if x,ok,e:=lr18DirectRows(out,v);ok||e!=nil{return x,ok,e}
  x,e:=lr18Stock(out,v);return x,false,e
 }
 m,rows,e:=lr18BinaryView(v.raw)
 if e!=nil{return nil,true,bundleErr("manifest %s is malformed: %v",v.id,e)}
 if e=lr18JSONRules(m,v.id);e!=nil{return nil,true,e}
 if len(out)+len(rows)/manifestBinChunk>maxBundleChunkOccurrences{return nil,true,bundleErr("snapshot references more than %d chunk occurrences",maxBundleChunkOccurrences)}
 for i:=0;i<len(rows);i+=manifestBinChunk{
  r:=rows[i:i+manifestBinChunk]
  out=append(out,bundleChunkDesc{sha:[32]byte(r[:32]),length:binary.LittleEndian.Uint32(r[32:])})
 }
 return out,true,nil
}
''')
