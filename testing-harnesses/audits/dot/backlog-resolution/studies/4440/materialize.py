import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();a='''ceil:=func(x,k int64)int64{return x/k+int64(boolToJ2KInt(x%k!=0))}
 resolutions:=make([]int,0,c.Decomposition+1)
 for level:=0;level<=c.Decomposition;level++{
  step:=int64(1)<<uint(c.Decomposition-level);x0,x1:=ceil(x,step),ceil(X,step);y0,y1:=ceil(y,step),ceil(Y,step)
  if x1>x0&&y1>y0{if (x1-1)/32768!=x0/32768||(y1-1)/32768!=y0/32768{return fail("multiple precincts")};resolutions=append(resolutions,level)}
 }'''
b='resolutions,e:=j2kSimpleResolutionLevels(g,c,p.Tile);if e!=nil{return JPEG2000ReducedTile{},e}'
assert old.count(a)==1
s=old.replace(a,b)+'\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
