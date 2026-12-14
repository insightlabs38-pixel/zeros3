from pathlib import Path
import hashlib,sys
b=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=b.decode()
def one(a,c):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,c)
a='''// rootCommitReq is one object-root commit waiting for the journal.
type rootCommitReq struct {
	bucket, key, manUUID string
	manSHA               [32]byte
	man                  manifestV1'''
c='''// rootCommitMeta contains the manifest fields the visibility journal
// and current namespace row need. The full manifest is already staged
// by the caller and need not follow DELETE or serial requests.
type rootCommitMeta struct {
    TotalLength int64
    ETag, ContentType, VersionID string
}

func rootCommitMetaOf(m *manifestV1) rootCommitMeta {
    return rootCommitMeta{m.TotalLength,m.ETag,m.ContentType,m.VersionID}
}

// rootCommitReq is one object-root commit waiting for the journal.
type rootCommitReq struct {
	bucket, key, manUUID string
	manSHA               [32]byte
	man                  rootCommitMeta'''
one(a,c)
one("manSHA: sum, man: i.man, check: i.check, seg: recs","manSHA: sum, man: rootCommitMetaOf(&i.man), check: i.check, seg: recs")
one("manSHA: manSHA, man: man, check: check}","manSHA: manSHA, man: rootCommitMetaOf(&man), check: check}")
Path(sys.argv[2]).write_text(s)
