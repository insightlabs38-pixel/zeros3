import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
assert 'func (v *ExactGzipSourceView) ReadAt(' not in s
a=s.index('type ExactGzipSourceView struct {');b=s.index('\n}',a)
s=s[:a]+s[a:b]+'\n\tseek *dfSeek'+s[b:]
needle='''	if _, e = view.write(ctx, io.Discard); e != nil {
		return nil, e
	}
	return view, nil'''
assert s.count(needle)==1
s=s.replace(needle,'''\tif _, e = view.write(ctx, io.Discard); e != nil {
		return nil, e
	}
    // The complete sequential proof above checked every unit bit offset.
    seek,e:=newDFSeek(sk,r.Source.Size,view.bits,len(view.bits))
    if e!=nil{return nil,e}
    seek.unit=func(_ *repCall,k int)([]byte,error){
        if k<0||k>=len(view.recipe.Units){return nil,fmt.Errorf("exact gzip: unit index")}
        return view.recipe.Units[k],nil
    }
    view.seek=seek
	return view, nil''',1)
needle='\tv.bits = nil\n\treturn err'
assert s.count(needle)==1
s=s.replace(needle,'\tv.bits = nil\n\tv.seek = nil\n\treturn err',1)
impl=pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()
s+='\n'+impl+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
