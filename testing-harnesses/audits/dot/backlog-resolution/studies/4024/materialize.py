import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
p=pathlib.Path(__file__).parent
body=p.joinpath('mixed.go.txt').read_text();part=subprocess.check_output(['gofmt'],input=('package main\n'+body).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n'
needle='// FileTreeComposeORC assembles compatible unencrypted flat floating-column'
assert s.count(needle)==1;s=s.replace(needle,part+'// FileTreeComposeORC assembles compatible unencrypted supported ORC columns',1)
a=s.index('func (s *Store) FileTreeComposeORC(');b=s.index('// ---- protocol buffers',a);f=s[a:b]
f=f.replace('var stats []orcComposeFloatStat','var stats []orcComposeFloatStat\n\tvar mixedStats []orcComposeMixedStat\n\tvar mixed bool',1)
a0=f.index('\t\tfor j, field := range ff.by[4] {');b0=f.index('\n\t\tcontent, e :=',a0)
f=f[:a0]+'''\t\tkinds, parents, flatFloat, e := orcComposeScalarTypes(ff.by[4])
\t\tif e != nil { return ComposeResult{}, e }
\t\tif i == 0 { mixed = !flatFloat; mixedStats = make([]orcComposeMixedStat, d.Types); for j, k := range kinds { mixedStats[j].kind = k } }
\t\tif mixed == flatFloat { return fail("incompatible statistic policy") }
'''.rstrip()+f[b0:]
needle='''\t\t\tif e := stats[j].merge(v.data, j == 0, d.Rows); e != nil {
\t\t\t\treturn ComposeResult{}, e
\t\t\t}'''
assert f.count(needle)==1;f=f.replace(needle,'''\t\t\tif mixed { if e := mixedStats[j].merge(v.data, j == 0 || parents[j] == 0, j == 0, d.Rows); e != nil { return ComposeResult{}, e } } else if e := stats[j].merge(v.data, j == 0, d.Rows); e != nil { return ComposeResult{}, e }''')
needle='''\tfor _, st := range stats {
\t\tfooter = orcComposeBytes(footer, 7, st.encode())
\t}''';assert f.count(needle)==1;f=f.replace(needle,'''\tif mixed { for _, st := range mixedStats { footer = orcComposeBytes(footer, 7, st.encode()) } } else { for _, st := range stats { footer = orcComposeBytes(footer, 7, st.encode()) } }''')
f=subprocess.check_output(['gofmt'],input=('package main\n'+f).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n';s=s[:a]+f+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
