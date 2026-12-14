import sys,hashlib
from pathlib import Path
b=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=b.decode()
a="""func (r deleteResultXML) appendXML(b []byte) []byte {
	b = append(b, xml.Header+"<DeleteResult>"...)"""
c="""var ma3091Mode atomic.Uint32 // test-only response arms
func (r deleteResultXML) appendXML(b []byte) []byte {
    if ma3091Mode.Load()&1!=0 && len(r.Deleted)+len(r.Errors)>=32 {
        extra:=len(xml.Header+"<DeleteResult></DeleteResult>")
        for _,d:=range r.Deleted{
            extra+=len("<Deleted><Key></Key></Deleted>")+len(d.Key)
        }
        for _,e:=range r.Errors{
            extra+=len("<Error><Key></Key><Code></Code><Message></Message></Error>")+len(e.Key)+len(e.Code)+len(e.Message)
        }
        b=slices.Grow(b,extra)
    }
	b = append(b, xml.Header+"<DeleteResult>"...)"""
assert s.count(a)==1;s=s.replace(a,c)
a="""out := deleteResultXML{}
	accepted := 0"""
c="""out := deleteResultXML{}
    if ma3091Mode.Load()&2!=0 && len(req.Objects)>=64{
        successes:=0
        for _,m:=range mutations{if m.err==nil{successes++}}
        if !req.Quiet {out.Deleted=make([]deletedXML,0,successes)}
        out.Errors=make([]deleteErrorXML,0,len(req.Objects)-successes)
    }
	accepted := 0"""
assert s.count(a)==1;s=s.replace(a,c)
Path(sys.argv[2]).write_text(s)
