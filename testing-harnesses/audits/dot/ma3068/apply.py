import hashlib, sys
from pathlib import Path
src=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(src)).encode()+b"\x00"+src).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=src.decode()
def once(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
lo=s.index("func (t *nsTable) iter(from string) *nsTableIter {")
hi=s.index("\nfunc (it *nsTableIter) load()",lo)
old=s[lo:hi]
assert old.count("return it")==5
mid=old.split("\n\tif t == nil",1)[1].replace("return it","return")
once(old, """func (t *nsTable) iter(from string) *nsTableIter {
    it := &nsTableIter{t: t}
    it.ma3068Reset(from)
    return it
}

func (it *nsTableIter) ma3068Reset(from string) {
    t:=it.t
    *it = nsTableIter{t:t,key:it.key[:0]}
    if t == nil"""+mid)
start=s.index("func (s *Store) ListObjectsV2(")
end=s.index("\n// ======",start)
out=s[start:end]
def change(a,b):
    global out
    assert out.count(a)==1,a
    out=out.replace(a,b)
change("var lastGroup, last []byte", """arm:=ma3068Arm.Load()
    var lastGroup, last []byte
    var groupString, lastString string""")
change("if haveGroup && bytes.Equal(cp, lastGroup) {", """sameGroup := false
                if haveGroup {
                    if arm & 2 != 0 { sameGroup=string(cp)==groupString } else { sameGroup=bytes.Equal(cp,lastGroup) }
                }
                if sameGroup {""")
change("end := nsPrefixEnd(string(cp))", """var g string
                        if arm & 2 != 0 { g=groupString } else { g=string(cp) }
                        end := nsPrefixEnd(g)""")
change("view.seek(nsKey(bucket, end))", """target:=nsKey(bucket,end)
                        if arm & 1 != 0 {
                            view.base.ma3068Reset(target)
                            for _,l:=range view.layers { l.seek(target) }
                        } else { view.seek(target) }""")
change("""page.commonPrefixes = append(page.commonPrefixes, string(cp))
				lastGroup = append(lastGroup[:0], cp...)
				haveGroup, folded = true, 0
				last = append(last[:0], cp...)""", """group:=string(cp)
                page.commonPrefixes = append(page.commonPrefixes, group)
                if arm & 2 != 0 {
                    groupString,lastString=group,group
                } else {
                    lastGroup = append(lastGroup[:0], cp...)
                    last = append(last[:0], cp...)
                }
                haveGroup, folded = true, 0""")
change("last = append(last[:0], key...)", "if arm & 2 != 0 { lastString=k } else { last = append(last[:0], key...) }")
change("page.lastConsumedKey = string(last)", "if arm & 2 != 0 { page.lastConsumedKey=lastString } else { page.lastConsumedKey=string(last) }")
s=s[:start]+"var ma3068Arm atomic.Uint32 // experiment only\n\n"+out+s[end:]
Path(sys.argv[2]).write_text(s)
