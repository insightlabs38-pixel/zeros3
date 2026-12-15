from pathlib import Path
s=Path('ma3470/ma3470_test.go').read_text().replace('MA3470','MA3481').replace('ma3470ReusePricing','ma3481PriceOnly').replace('ma3470Constructions','ma3481Constructions').replace('ma3470PricingCodec','ma3481PricingCodec')
i=s.index('\treused := newPackCompressor()');j=s.index('\n\tdefer ma3481PriceOnly.Store',i)
s=s[:i]+'''	for _,size:=range []int{0,1,7,32,4095,4096,4097,8192,32767,32768,65535,65536,131072,256<<10} {
		for i:=0;i<8;i++{
			data:=genRandomBytes(int64(348100+i),size)
			if i%3==0 { for j:=range data {data[j]=byte(j%47)} }
			if i%3==1 { copy(data[len(data)/2:],bytes.Repeat([]byte("periodic."),len(data)/9+1)) }
			want,_:=newPackCompressor().encode(data)
			if got:=packPriceLen(data);got!=int64(len(want)){t.Fatalf("pack price exact size=%d case=%d got=%d want=%d",size,i,got,len(want))}
		}
	}
'''+s[j:]
s=s.replace('mixed fresh/reused codec bytes, allocation-only raw pricing and genuine cache/apply paths','exact writer and derived counting prices across 112 boundary cases, raw pricing and genuine cache/apply paths')
Path('ma3481/ma3481_test.go').write_text(s)
