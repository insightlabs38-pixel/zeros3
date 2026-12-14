from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''func (r deleteResultXML) appendXML(b []byte) []byte {
	b = append(b, xml.Header+"<DeleteResult>"...)'''
b='''func (r deleteResultXML) appendXML(b []byte) []byte {
    if len(r.Deleted)+len(r.Errors)>=32 {
        // Reserve fixed markup and unescaped field bytes. Escaping, when
        // needed, still uses the original append path.
        extra:=len(xml.Header+"<DeleteResult></DeleteResult>")
        for _,d:=range r.Deleted{
            extra+=len("<Deleted><Key></Key></Deleted>")+len(d.Key)
        }
        for _,e:=range r.Errors{
            extra+=len("<Error><Key></Key><Code></Code><Message></Message></Error>")+len(e.Key)+len(e.Code)+len(e.Message)
        }
        b=slices.Grow(b,extra)
    }
	b = append(b, xml.Header+"<DeleteResult>"...)'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
