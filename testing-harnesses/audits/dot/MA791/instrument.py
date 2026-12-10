from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repZSParse(');b=s.index('p.run()',a)
part=s[a:b]
old='''func repZSParse(r io.Reader, plain io.Writer, units io.Writer, opt repZSOptions) (*repZSResult, error) {
'''
new=old+'''	return ma791ParseSized(r,plain,units,opt,1<<20)
}

func ma791ParseSized(r io.Reader,plain io.Writer,units io.Writer,opt repZSOptions,buf int)(*repZSResult,error){
'''
assert part.count(old)==1 and 'NewReaderSize(r, 1<<20)' in part
s=s[:a]+part.replace(old,new).replace('NewReaderSize(r, 1<<20)','NewReaderSize(r,buf)')+s[b:]
a=s.index('func repSSanalyzeZstdFrame(');b=s.index('func repSSreplayZstdFrame(',a)
part=s[a:b]
old='	res, err := repZSParse(bytes.NewReader(payload), &plain, &units, repZSOptions{repZSLimits: repSSzstdLimits(lim)})'
new='''	var res *repZSResult
	var err error
	opt:=repZSOptions{repZSLimits: repSSzstdLimits(lim)}
	if ma791Sized{
		res,err=ma791ParseSized(bytes.NewReader(payload),&plain,&units,opt,max(512,min(len(payload),1<<20)))
	}else{
		res,err=repZSParse(bytes.NewReader(payload),&plain,&units,opt)
	}'''
assert part.count(old)==1
s=s[:a]+'var ma791Sized bool\n\n'+part.replace(old,new)+s[b:]
p.unlink();p.write_text(s)
