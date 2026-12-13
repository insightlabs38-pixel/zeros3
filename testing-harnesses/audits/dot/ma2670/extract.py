from pathlib import Path
import re,sys
src=Path(sys.argv[1]).read_text()
def function(name):
    lo=src.index(name)
    hi=src.index('\n}',lo)+2
    return src[lo:hi]+"\n"
text='''package main
import ("bytes";"crypto/hmac";"crypto/sha256";"encoding/binary";"encoding/hex";"errors";"hash";"slices")
type objectEntry struct {
    manifestUUID string
    manifestSHA256 [32]byte
    size int64
    seq uint64
    contentType, etag string
}
'''
for n in ['nsDictMax','nsFlagUUID','nsFlagETag']:
    v=re.search(r'(?m)^\s*'+n+r'\s+=\s+([^/\n]+)',src)
    if v:text+='const '+n+' = '+v[1].strip()+'\n';continue
    v=re.search(r'(?m)^\s*'+n+r'\s+byte\s+=\s+([^/\n]+)',src)
    assert v,n
    text+='const '+n+' byte = '+v[1].strip()+'\n'
for f in ['func nsParseUUID(', 'func nsParseETag(', 'type nsDict struct', 'func newNSDict(', 'func (d *nsDict) appendRef(', 'func nsAppendIdentity(', 'func (d *nsDict) appendObject(', 'func appendManifestString(']:
    text+=function(f)
a=src.index('const (\n\tmetaPageMagic')
b=src.index('func decodeMetadataPage(',a)
page=src[a:b]
assert page.count('func (b *metadataTreeBuilder) add(')==1
assert page.count('if b.cut(key, len(b.leaf.body)+b.dictBytes) {')==1
page=page.replace('metadataTreeBuilder struct {','metadataTreeBuilder struct {\n trialLeafTarget int\n trialMask byte')
page=page.replace('if b.cut(key, len(b.leaf.body)+b.dictBytes) {',
    'if (b.trialLeafTarget==0 && b.cut(key,len(b.leaf.body)+b.dictBytes)) || (b.trialLeafTarget>0 && b.cutTrialLeaf(key,len(b.leaf.body)+b.dictBytes)) {')
text+=page+'''
func (b *metadataTreeBuilder) cutTrialLeaf(key []byte, n int) bool {
 if n<b.trialLeafTarget{return false}
 b.boundary.Reset();b.boundary.Write(key)
 var digest [32]byte;b.boundary.Sum(digest[:0])
 return digest[0]&b.trialMask==0
}
'''
Path(sys.argv[2]).write_text(text)
