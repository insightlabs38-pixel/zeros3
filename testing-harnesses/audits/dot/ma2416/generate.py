from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func multipartETag(');b=s.index('// multipartReader',a)
assert 'hex.DecodeString(p.etag)' in s[a:b]
p.write_text(s[:a]+'''func multipartETag(parts []*multipartPart) (string, error) {
    h := md5.New() //nolint:gosec // S3-compatible multipart ETag construction, not a security use of MD5.
    // Reuse bounded scratch and hash groups of whole binary part tags.
    var block [16*md5.Size]byte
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
        if used==len(block){h.Write(block[:used]);used=0}
    }
    if used>0 {h.Write(block[:used])}
    return hex.EncodeToString(h.Sum(nil))+"-"+strconv.Itoa(len(parts)),nil
}

'''+s[b:])
