import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
start=s.index('func ReplayExactMeshoptAttributeRecipe(')
head=s[start:s.index(' {\n',start)]
s=s.replace(head,head+''' {
\treturn replayMeshoptAttributeRecipe(ctx, recipe, plain, dst, wireSize, wireSHA, plainSHA, l, nil)
}

'''+head.replace('ReplayExactMeshoptAttributeRecipe','replayMeshoptAttributeRecipe').replace('l MeshoptAttributeRecipeLimits)', 'l MeshoptAttributeRecipeLimits, point func(int64,int64,int64)error)'),1)
a=s.index('func replayMeshoptAttributeRecipe')
# extract unchanged block replay geometry as helper; keep all prior checks
start=s.index('\t\tmeshoptRecipeDeltas(p, prior, channels, delta, n, stride)',a)
end=s.index('\n\t\toff += int64(n)',start)
body=s[start:end]
body=body.replace('meshoptRecipeDeltas(p,','meshoptRecipeDeltas(raw,').replace('meshoptRecipeControls(&data,','meshoptRecipeControls(data,').replace('return written, ','return ')
s=s[:start]+'''        if e=meshoptReplayRecipeBlock(&data,version,stride,n,p,prior,channels,delta,write);e!=nil{return written,e}'''+s[end:]
a=s.index('func replayMeshoptAttributeRecipe')
needle='\ttable := [3][4]int{{0, 2, 4, 8}, {0, 1, 2, 4}, {1, 2, 4, 8}}\n'
i=s.index(needle,a);s=s[:i]+s[i+len(needle):]
needle='\t\tn := int(min(rows, count-off))'
i=s.index(needle,a);s=s[:i]+'''        if point!=nil{if e:=point(off,data.pos,written);e!=nil{return written,e}}
'''+s[i:]
helper='''func meshoptReplayRecipeBlock(data *meshoptRecipeInput,version,stride,n int,raw,prior,channels,delta []byte,write func([]byte)error)error{
\ttable := [3][4]int{{0, 2, 4, 8}, {0, 1, 2, 4}, {1, 2, 4, 8}}
'''+body+'\n\treturn nil\n}\n'
s+='\n'+helper+'\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
