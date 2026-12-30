import pathlib,sys,difflib,re
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
needle='kind != 0 && kind != 1 && kind != 2 && kind != 5';assert s.count(needle)==1;s=s.replace(needle,'kind != 0 && kind != 1 && kind != 2 && kind != 4 && kind != 5')
a=s.index('type ORCPhysicalDirectory struct {');b=s.index('// ---- protocol buffers',a);f=s[a:b]
f,n=re.subn(r'^\tCompression[ \t]+uint64\n','\tCompression, Calendar uint64\n',f,flags=re.M);assert n==1
needle='''\tml, e := one(f, 5, 0, false)
\tif e != nil || ml > uint64(out.PostscriptOffset-3)-fl {
\t\treturn bad("metadata size")
\t}''';assert f.count(needle)==1;f=f.replace(needle,needle+'''
\tstripeStats, e := one(f, 7, 0, false)
\tif e != nil || stripeStats != 0 { return bad("unsupported separate stripe statistics") }''')
needle='''\tencStats, e := one(f, 11, 0, false)
\tif e != nil || encStats != 0 {
\t\treturn bad("encrypted statistics")
\t}''';assert f.count(needle)==1;f=f.replace(needle,'''\tout.Calendar, e = one(f, 11, 0, false)
\tif e != nil || out.Calendar > 2 { return bad("unsupported calendar") }''')
needle='''\t\t\t\t} else {
\t\t\t\t\tq, e := pqUnzstdCheck(p, int(block), nil, true)''';assert f.count(needle)==1;f=f.replace(needle,'''\t\t\t\t} else if kind == 4 {
\t\t\t\t\tq, _, e := hcLz4z3Decode(p, -1, hcLz4z3Limits{MaxDecoded: int(block), MaxSeqs: int(block)/4 + 1})
\t\t\t\t\tif e != nil { return nil, e }
\t\t\t\t\tp = q
\t\t\t\t} else {
\t\t\t\t\tq, e := pqUnzstdCheck(p, int(block), nil, true)''');s=s[:a]+f+s[b:]
a=s.index('func (x *orcGroupRead) chunk(');b=s.index('// whole uses exact source',a);f=s[a:b];needle='\t\tcase 5:\n';assert f.count(needle)==1;f=f.replace(needle,'''\t\tcase 4:
\t\t\tq, _, e := hcLz4z3Decode(p, -1, hcLz4z3Limits{MaxDecoded: int(lim), MaxSeqs: int(lim)/4 + 1})
\t\t\tif e != nil { return nil, e }
\t\t\tp = q
'''+needle);s=s[:a]+f+s[b:]
# Scope-local gofmt to keep the exact source patch tidy.
import subprocess
a=s.index('type ORCPhysicalDirectory struct {');b=s.index('// ---- protocol buffers',a);f=s[a:b];f=subprocess.check_output(['gofmt'],input=('package main\n'+f).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n';s=s[:a]+f+s[b:]
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
