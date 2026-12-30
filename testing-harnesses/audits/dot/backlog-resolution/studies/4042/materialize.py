import pathlib,sys,difflib,re,subprocess
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
# Same independently scoped calendar correction as 4041, needed on this exact mixed parent.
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
f=subprocess.check_output(['gofmt'],input=('package main\n'+f).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n';s=s[:a]+f+s[b:]
a=s.index('// orcComposeScalarTypes validates');b=s.index('// FileTreeComposeORC assembles compatible',a);part=pathlib.Path(__file__).with_name('mixed.go.txt').read_text();part=subprocess.check_output(['gofmt'],input=('package main\n'+part).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n';s=s[:a]+part+s[b:]
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
