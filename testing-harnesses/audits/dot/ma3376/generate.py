"""Extract the single-pass age candidate with shared typed field decoders."""
from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3372/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
s=s.replace("var ma3372Selective atomic.Bool\n","")
s=s.replace("ma3372Selective.Load()&&v.from<0&&cutoff!=nil","v.from<0&&cutoff!=nil")
s=s.replace("ma3372SelectStoredHistory","selectStoredHistoryAge").replace("ma3372SkipIdentity","skipUnselectedHistoryIdentity")
# Preserve the incumbent decoder's original time/error ordering; use
# the same typed-field decoder for the materialized selectable path.
i=s.index("func (g *nsGen) decodeHistory(")
j=s.index("\n// skipRef",i)
orig=s[i:j]
u=orig.index("\n\t\tif flags&nsFlagUTC != 0")
v=orig.index("\n\t\tout = append(out, v)",u)
new='''		when, err := r.readHistoryTime(flags)
		if err != nil {
			return nil, err
		}
		v.archivedAt = when
		if err := r.readHistoryFields(flags, v); err != nil {
			return nil, err
		}'''
orig=orig[:u]+"\n"+new+orig[v:]
helpers='''
func (r *nsReader) readHistoryTime(flags byte) (time.Time,error) {
    if flags&nsFlagUTC!=0{
        sec,w:=binary.Varint(r.b)
        if w<1{return time.Time{},errNSCorrupt}
        r.b=r.b[w:]
        return time.Unix(sec,int64(r.uv())).UTC(),nil
    }
    var t time.Time
    err:=t.UnmarshalBinary(r.lenBytes())
    return t,err
}

func (r *nsReader) readHistoryFields(flags byte,v *historyVersionEntry)error {
    v.reason=r.ref()
    v.contentType=r.ref()
    copy(v.manifestSHA256[:],r.take(sha256.Size))
    v.size=int64(r.uv())
    v.manifestUUID,v.etag=r.identity(flags)
    switch{
    case flags&nsFlagVersionID==0:
        v.versionID=v.manifestUUID
    case flags&nsFlagIDUUID!=0:
        if raw:=r.take(16);r.err==nil{v.versionID=string(nsAppendUUID(nil,raw))}
    default:
        v.versionID=string(r.lenBytes())
    }
    if r.err!=nil||v.size<0{return errNSCorrupt}
    return nil
}
'''
s=s[:i]+helpers+"\n"+orig+s[j:]
i=s.index("func selectStoredHistoryAge(")
v=s[i:]
q='''        var archived time.Time
        if flags&nsFlagUTC!=0{
            sec,w:=binary.Varint(r.b)
            if w<1{return nil,0,false}
            r.b=r.b[w:]
            archived=time.Unix(sec,int64(r.uv())).UTC()
        }else if err:=archived.UnmarshalBinary(r.lenBytes());err!=nil{return nil,0,false}
'''
assert v.count(q)==1
v=v.replace(q,'''        archived,err:=r.readHistoryTime(flags)
        if err!=nil||r.err!=nil{return nil,0,false}
''')
i2=v.index("            e:=&historyVersionEntry{seq:seq,archivedAt:archived}")
j2=v.index("            out=append(out,e)",i2)
v=v[:i2]+'''            e:=&historyVersionEntry{seq:seq,archivedAt:archived}
            if err:=r.readHistoryFields(flags,e);err!=nil{return nil,0,false}
'''+v[j2:]
b.write_text(s[:i]+v)
