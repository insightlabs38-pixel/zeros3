from pathlib import Path
import sys
root,out,layout,ident,key,body=sys.argv[1:]
r=Path(root)
def get(case):
 return (r/case/'zeros3.go').read_text()
def frag(s,a,b):
 i=s.index(a);return i,s.index(b,i)
s=get('base')
def splice(case,a,b,from_a=None):
 global s
 i,j=frag(s,a,b);z=get(case);k,l=frag(z,from_a or a,b)
 s=s[:i]+z[k:l]+s[j:]
if layout!='base':
 assert layout in ('reserve','direct','batch')
 splice(layout,'func repCLbuildSecsAt(', '// Port source: zeros3-z3/clrz3/helpers_at.go\nfunc repCLbodyPredAt')
if body=='body':
 splice(body,'func repCLbodyPredAt(', '// Port source: zeros3-z3/clrz3/ident.go\nconst (')
else:
 assert body=='base'
if ident!='base':
 assert ident in ('icap','istream','iscratch')
 splice(ident,'func (c *repCLCtx) entryIdentity(', '// Port source: zeros3-z3/clrz3/ident.go\n// id returns')
if key=='prefix':
 splice(key,'func repCLlp(', '// Port source: zeros3-z3/clrz3/ident.go\n// strAt')
elif key in ('strpart','keypart'):
 splice(key,'func (c *repCLCtx) key(', '// Port source: zeros3-z3/clrz3/ident.go\nfunc (c *repCLCtx) owner','type repCLKeyPart struct')
else:
 assert key=='base'
Path(out).write_text(s)
