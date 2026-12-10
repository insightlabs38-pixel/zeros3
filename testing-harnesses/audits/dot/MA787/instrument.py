from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repSSdecodeLZ4Block(');b=s.index('func repSSreplayLZ4Block(',a)
old='	plain, _, err := hcLz4z3Decode(payload[k:], int(n), repSSlz4Limits(lim))'
new='''	var plain []byte
	var err error
	if ma787PayloadOnly {
		plain,_,err=ma784DecodeMode(payload[k:],nil,int(n),repSSlz4Limits(lim),nil,false)
	}else{
		plain,_,err=hcLz4z3Decode(payload[k:],int(n),repSSlz4Limits(lim))
	}'''
seg=s[a:b];assert seg.count(old)==1
p.unlink();p.write_text(s[:a]+'var ma787PayloadOnly bool\n\n'+seg.replace(old,new)+s[b:])
