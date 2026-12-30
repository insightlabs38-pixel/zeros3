import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text()
assert old.count('type FASTARecordView struct {')==1 and 'func (v *FASTAFileView) FAI(' not in old
a=old.index('type FASTARecordView struct {');b=old.index('\n}',a)
f=old[a:b];assert f.count('closed')==1
s=old[:a]+f+'\n\tgraphic                    bool'+old[b:]
needle='anyCase := false\n\tfor off := int64(0); off < v.size;'
assert s.count(needle)==1
s=s.replace(needle,'anyCase := false\n\tv.graphic = true\n\tfor off := int64(0); off < v.size;',1)
needle='''		for _, x := range b {
			if fastaRecordUpper(x) != x {
				return fail("noncanonical core")
			}
		}'''
assert s.count(needle)==1
s=s.replace(needle,'''\t\tfor _, x := range b {
			if fastaRecordUpper(x) != x {
				return fail("noncanonical core")
			}
			if x < 33 || x > 126 {
				v.graphic = false
			}
		}''',1)
a=s.index('type FASTAFileView struct {');b=s.index('\n}',a)
s=s[:a]+s[a:b]+'\n\tfaiSafe bool'+s[b:]
for x,y in (
 ('h := sha256.New()\n\tscratch := make([]byte, 65536)\n\tfor off := int64(0); off < view.size;', 'h := sha256.New()\n\tscratch := make([]byte, 65536)\n\tview.faiSafe = true\n\tfor off := int64(0); off < view.size;'),
 ('view.readAt(p, off)', 'view.readAt(p, off, &view.faiSafe)'),
 ('func (v *FASTAFileView) readAt(p []byte, off int64)', 'func (v *FASTAFileView) readAt(p []byte, off int64, faiSafe *bool)'),
 ('return v.readAt(p, off)', 'return v.readAt(p, off, nil)'),
 ('at := x.body + line*x.width + ls - a\n\t\t\t\t\tj += copy(dst[j:], semantic[at:at+rs-ls])','at := x.body + line*x.width + ls - a\n\t\t\t\t\tif faiSafe != nil && ls == 0 && (semantic[at] == \'>\' || semantic[at] == \';\') {\n\t\t\t\t\t\t*faiSafe = false\n\t\t\t\t\t}\n\t\t\t\t\tj += copy(dst[j:], semantic[at:at+rs-ls])'),
):
 assert s.count(x)==1,(x,s.count(x))
 s=s.replace(x,y,1)
impl=pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()
s+='\n'+impl+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
