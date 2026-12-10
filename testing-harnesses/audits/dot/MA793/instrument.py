from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repZSParse(');b=s.index('p.run()',a)
part=s[a:b]
hdr='func repZSParse(r io.Reader, plain io.Writer, units io.Writer, opt repZSOptions) (*repZSResult, error) {\n'
assert part.count(hdr)==1
part=part.replace(hdr,hdr+'''	return ma793ParseSized(r,plain,units,opt,1<<20)
}

func ma793ParseSized(r io.Reader,plain io.Writer,units io.Writer,opt repZSOptions,size int)(*repZSResult,error){
''').replace('bufio.NewReaderSize(r, 1<<20)','bufio.NewReaderSize(r,size)')
s=s[:a]+part+s[b:]
a=s.index('func repSSanalyzeZstdFrame(');b=s.index('func repSSreplayZstdFrame(',a)
seg=s[a:b]
hdr='func repSSanalyzeZstdFrame(payload []byte, want int64, lim repSSLimits) ([]byte, []byte, error) {\n'
assert seg.count(hdr)==1
seg=seg.replace(hdr,hdr+'''	return ma793Frame(payload,want,lim,false,1<<20)
}

func ma793Frame(payload []byte,want int64,lim repSSLimits,explicit bool,buf int)([]byte,[]byte,error){
''')
seg=seg.replace('repZSParse(bytes.NewReader(payload), &plain, &units, repZSOptions{repZSLimits: repSSzstdLimits(lim)})','ma793ParseSized(bytes.NewReader(payload),&plain,&units,repZSOptions{repZSLimits:repSSzstdLimits(lim),NoSeqModel:explicit},buf)')
extra='''var ma793Mode int
var ma793Used atomic.Int64

func ma793Read(payload []byte,lim repSSLimits)([]byte,error){
	n,k:=binary.Uvarint(payload)
	lim=lim.norm()
	if k>0&&n>0&&n<=64<<10&&n<=uint64(lim.MaxDecoded)&&len(payload)<=64<<10&&repSSzstdLimits(lim).MaxIRBytes>=8<<20 {
		buf:=1<<20
		if ma793Mode==2{buf=max(512,len(payload[k:]))}
		if plain,_,err:=ma793Frame(payload[k:],int64(n),lim,true,buf);err==nil{
			ma793Used.Add(1)
			return plain,nil
		}
	}
	plain,_,err:=repSSanalyzeZstdBlock(payload,lim)
	return plain,err
}

'''
s=s[:a]+extra+seg+s[b:]
a=s.index('func repSSDecodeBlock(');b=s.index('// Port source:',a)
part=s[a:b]
mark='	case repSSCompZstd:\n'
assert part.count(mark)==1
part=part.replace(mark,mark+'''		if ma793Mode!=0 {d,e:=ma793Read(b.Payload,lim);return d,nil,e}
''')
p.unlink();p.write_text(s[:a]+part+s[b:])
