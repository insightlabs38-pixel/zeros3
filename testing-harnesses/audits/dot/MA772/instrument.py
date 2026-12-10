from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func (t *nsTable) readPage(');b=s.index('// check validates',a)
old=s[a:b]
sep=old.index('\tvar next []byte')
body=old[old.index('\tn := int('):sep]
tail=old[sep:]
split='''func (t *nsTable) ma772Body(i int, buf []byte) ([]byte,error) {
'''+body+'''	return buf,nil
}

func (t *nsTable) readPage(i int, buf []byte) ([]byte, error) {
	b,err:=t.ma772Body(i,buf)
	if err!=nil{return nil,err}
	buf=b
'''+tail
s=s[:a]+split+s[b:]
a=s.index('func nsValidatePage(');b=s.index('func (p nsPage) restart(',a)
old=s[a:b]
v=old[old.index('\tp, err :='):]
v=v.replace('var key, prev []byte','var key, prev,payload []byte').replace('if pos, key, _, err', 'if pos, key, payload, err')
v=v.replace('if bytes.IndexByte(key, 0) < 0 ||','sep:=bytes.IndexByte(key,0)\n\t\tif sep < 0 ||')
v=v.replace('prev = append(prev[:0], key...)','''prev = append(prev[:0], key...)
		if visit!=nil {
			if err:=visit(key[:sep],payload);err!=nil{return err}
		}''')
s=s[:a]+'''func nsValidatePage(b, first, next []byte) error {
	return ma772ValidatePage(b,first,next,nil)
}

func ma772ValidatePage(b,first,next []byte,visit func([]byte,[]byte) error) error {
'''+v+s[b:]
a=s.index('func (g *nsGen) check()');b=s.index('func nsCheckRows',a)
old=s[a:b]
x='''			var buf, scratch []byte'''
new=x+'''
			last := ""
			count := 0
			flush := func(){
				if count != 0 {
					buckets[w][last] += count
					count=0
				}
			}
			add := func(b []byte){
				if !ma772Bucket {
					buckets[w][string(b)]++
					return
				}
				if last != string(b) {
					flush()
					last = string(b)
				}
				count++
			}
			defer flush()
'''
assert old.count(x)==1;old=old.replace(x,new)
x='''				if buf, err = j.t.readPage(j.i, buf); err == nil {
					n, err = nsCheckRows(buf, j.t.hist, g.strs, &scratch, buckets[w])
				}'''
new='''				if ma772Fuse {
					if buf, err = j.t.ma772Body(j.i,buf);err==nil{
						var next []byte
						if j.i+1<j.t.pages(){next=j.t.firstKey(j.i+1)}
						err=ma772ValidatePage(buf,j.t.firstKey(j.i),next,func(bucket,payload []byte) error {
							var err error
							if j.t.hist {
								scratch,err=historyRoots(payload,scratch,g.strs,func([]byte,[32]byte){})
							} else{
								scratch,_,err=objectRoot(payload,scratch[:0],g.strs)
								add(bucket)
							}
							n++
							return err
						})
					}
				} else if buf, err = j.t.readPage(j.i, buf); err == nil {
					if ma772Bucket {
						n,err=ma772CheckRows(buf,j.t.hist,g.strs,&scratch,add)
					} else {
						n,err=nsCheckRows(buf,j.t.hist,g.strs,&scratch,buckets[w])
					}
				}'''
assert old.count(x)==1;old=old.replace(x,new)
s=s[:a]+'var ma772Fuse, ma772Bucket bool\n\n'+old+s[b:]
a=s.index('func nsCheckRows');b=s.index('// nsPage is',a)
new=s[a:b].replace('func nsCheckRows','func ma772CheckRows',1).replace('buckets map[string]int','add func([]byte)').replace('buckets[string(key[:bytes.IndexByte(key, 0)])]++','add(key[:bytes.IndexByte(key, 0)])')
s=s[:b]+new+s[b:]
p.unlink();p.write_text(s)
