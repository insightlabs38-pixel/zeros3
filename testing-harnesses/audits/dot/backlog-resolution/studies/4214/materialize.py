import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
# Insert directly after original function to preserve standalone incumbent helper.
anchor='func exactKeyTemplateWire('
assert s.count(anchor)==1
fn=pathlib.Path(__file__).with_name('implementation.go.txt').read_text()
i=s.index(anchor);s=s[:i]+fn+'\n'+s[i:]
# In exactKeyTemplate only, reuse request-local token and wire work buffers.
oldfn='func exactKeyTemplate('
start=s.index(oldfn);end=s.index('func exactKeyReadTemplate(',start);part=s[start:end]
# materializer supports both extracted unformatted and final gofmt native source.
import re
part,n=re.subn(r'(var headerBytes int64)',r'\1\n var q exactKeyNumeric\n var templateScratch []byte',part);assert n==1
part,n=re.subn(r'q\s*:=\s*exactKeySplit\(entry.Key\)\s*;?\s*p\s*:=\s*exactKeyTemplateWire\(q.literals\)',r'exactKeySplitInto4214(entry.Key,&q)\n templateScratch=exactKeyTemplateWireInto4214(templateScratch,q.literals)\n p:=templateScratch',part);assert n==1
part,n=re.subn(r'templates\s*=\s*append\(templates,\s*p\)',r'templates=append(templates,bytes.Clone(p))',part);assert n==1
s=s[:start]+part+s[end:]
out=pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch')
out.write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
