from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'recovery-df6970/src/zeros3.go').read_text()
a=s.index('func decodePutV2Fast(');b=s.index('\n}',a)+2
f=s[a:b]
k='func decodePutV2Fast(b []byte, p *journalPutPayloadV2, in *strIntern) bool {'
assert f.count(k)==1
f=f.replace(k,'func ma1155Fast(b []byte,p *journalPutPayloadV2,prev *journalArchivedVersionPayload,in *strIntern,mode int)(bool,string,bool){\n var have bool\n var rawKey []byte',1)
f=f.replace('return jsonMembers(b,','ok:=jsonMembers(b,',1)
tag='''p.Previous = new(journalArchivedVersionPayload)
				return decodeArchivedFast(val, p.Previous, in)'''
assert f.count(tag)==1
f=f.replace(tag,'''have=true
 if mode&1!=0{return decodeArchivedFast(val,prev,in)}
 p.Previous=new(journalArchivedVersionPayload)
 return decodeArchivedFast(val,p.Previous,in)''',1)
tag='*dst = jsonSameOrString(val, p.VersionID, p.ManifestUUID)'
assert f.count(tag)==1
f=f.replace(tag,'''if mode&2!=0&&slot==1{rawKey=val;return true}
 '''+tag,1)
assert f.endswith('\n}')
f=f[:-2]+'''
 var ck string
 if ok&&mode&2!=0{
  var sb strings.Builder
  sb.Grow(len(p.Bucket)+1+len(rawKey))
  sb.WriteString(p.Bucket)
  sb.WriteByte(0)
  sb.Write(rawKey)
  ck=sb.String()
  p.Key=ck[len(p.Bucket)+1:]
 }
 return have,ck,ok
}
func ma1155JSON(b []byte,in *strIntern,mode int)(p journalPutPayloadV2,prev journalArchivedVersionPayload,have bool,ck string,err error){
 var ok bool
 if have,ck,ok=ma1155Fast(b,&p,&prev,in,mode);!ok{
  p=journalPutPayloadV2{}
  prev=journalArchivedVersionPayload{}
  have,ck=false,""
  err=json.Unmarshal(b,&p)
 }
 if p.Previous!=nil{prev,have,p.Previous=*p.Previous,true,nil}
 return
}
'''
(p/'src/zeros3.go').write_text(s[:b]+'\n\n'+f+s[b:])
