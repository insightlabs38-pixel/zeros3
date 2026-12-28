import pathlib,sys
p=pathlib.Path('studies/3225');s=pathlib.Path(sys.argv[1]).read_text().splitlines();a=p.joinpath('syntax.go.txt').read_text().splitlines()[1:];a=['']+a
assert any('type batchArrowFB struct' in x for x in s) and not any('FileTreeComposeArrowIPCStreams(' in x for x in s)
p.joinpath('native.patch').write_text('--- a/zeros3.go\n+++ b/zeros3.go\n@@ -%d,3 +%d,%d @@\n'%(len(s)-2,len(s)-2,len(a)+3)+''.join(' '+x+'\n' for x in s[-3:])+''.join('+'+x+'\n' for x in a))
