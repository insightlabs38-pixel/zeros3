from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def replace(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
replace('type ncNumcoreObject struct {\n', '''const ncNumcoreFileStride = 64

type ncNumcoreFileAnchor struct {
 end, gap int64
}

type ncNumcoreObject struct {
 fileAnchors []ncNumcoreFileAnchor // checked, derived first-file-position index; not serialized
''')
replace('o.T = make([]ncNumcoreTDir, nt)\n\tfor i := range o.T {','''o.T = make([]ncNumcoreTDir, nt)
 if nt > ncNumcoreFileStride {
  o.fileAnchors = make([]ncNumcoreFileAnchor, 0, (nt-1)/ncNumcoreFileStride)
 }
 for i := range o.T {
  if i > 0 && i % ncNumcoreFileStride == 0 {
   o.fileAnchors = append(o.fileAnchors, ncNumcoreFileAnchor{prev, prev-tensorBytes})
  }''')
a=s.index('func (o *ncNumcoreObject) ReadRange(')
b=s.index('\n// ncNumcoreDecodeTokens',a)
old=s[a:b]
assert old.count('for ti := 0; ti <= len(o.T); ti++ {')==1
changed=old.replace('for ti := 0; ti <= len(o.T); ti++ {','''start := 0
 if len(o.fileAnchors) > 0 && off >= o.fileAnchors[0].end {
  i := sort.Search(len(o.fileAnchors), func(i int) bool { return o.fileAnchors[i].end > off })
  if i > 0 {
   anchor := o.fileAnchors[i-1]
   start, prev, gp = i*ncNumcoreFileStride, anchor.end, anchor.gap
  }
 }
 for ti := start; ti <= len(o.T); ti++ {''')
s=s[:a]+changed+s[b:]
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\nimport "context"\n'+old.replace(') ReadRange(',') stockReadRange1858('))
