from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func multipartETag(');b=s.index('// multipartReader',a)
old=s[a:b]
start='func multipartETag(parts []*multipartPart) (string, error) {'
assert old.count(start)==1
new='''var ma2413Mode int

'''+old.replace(start,start+'''
    if ma2413Mode!=0 {return ma2413MultipartETag(parts,ma2413Mode==2)}''')+'''
func ma2413MultipartETag(parts []*multipartPart,batch bool)(string,error){
    h:=md5.New() //nolint:gosec // Same non-security multipart wire ETag.
    var block [16*md5.Size]byte
    limit:=md5.Size
    if batch {limit=len(block)}
    used:=0
    for _,p:=range parts {
        if len(p.etag)!=2*md5.Size {
            return "",fmt.Errorf("multipart: part %d has a malformed stored etag",p.partNumber)
        }
        n,e:=hex.Decode(block[used:used+md5.Size],[]byte(p.etag))
        if e!=nil||n!=md5.Size {
            return "",fmt.Errorf("multipart: part %d has a malformed stored etag",p.partNumber)
        }
        used+=md5.Size
        if used==limit{h.Write(block[:used]);used=0}
    }
    if used>0 {h.Write(block[:used])}
    return hex.EncodeToString(h.Sum(nil))+"-"+strconv.Itoa(len(parts)),nil
}

'''
p.write_text(s[:a]+new+s[b:])
