from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
s=s.replace("TestMA4538ColdDictionarySource","TestMA4542NativeRecordConsumers").replace("MA4538 delayed=","MA4542 delayed=")
s=s.replace("idx int32","idx int32\n  body []byte\n  sum [32]byte",1)
x='b.addEncoded(sha256.Sum256(record), len(record), record, packCodecRaw)'
assert s.count(x)==1
s=s.replace(x,'''comp:=newPackCompressor();comp.blk=d;comp.blockLog=14
    record=append(record,bytes.Repeat(text[:8192],8)...)
    encoded,ok:=comp.encodeNative(record)
    if !ok||len(encoded)<36||!bytes.Equal(encoded[4:36],d.sha[:]){t.Fatal("actual cold record did not use dictionary")}
    sum:=sha256.Sum256(record)
    b.addEncoded(sum,len(record),encoded,packCodecNative)''')
s=s.replace('fixture{d, ls[0].pack}','fixture{d,ls[0].pack,record,sum}')
x='ma4538Observe = func(packDictKey) {'
assert s.count(x)==1
s=s.replace(x,'ma4540Observe = func(packDictKey)error {')
x='time.Sleep(3 * time.Millisecond)\n\t\t\t\t}\n\t\t\t}'
assert s.count(x)==1
s=s.replace(x,'time.Sleep(3*time.Millisecond)\n }\n return nil\n }')
s=s.replace('defer func() { ma4538Observe = nil }()','defer func() { ma4540Observe = nil }()')
i=s.rfind("\n",0,s.index("d, e := st.dictFor(f.idx)"))
j=s.rfind("\n",0,s.index("got <- e",i))
s=s[:i]+"""\n d,e:=s.casRead(f.sum)
    if e==nil && (!bytes.Equal(d,f.body)||sha256.Sum256(d)!=f.sum) {e=fmt.Errorf("real packed consumer bytes differ")}"""+s[j:]

s=s.replace('_, e := st.dictFor(f.idx)(f.d.sha)','_, e := s.casRead(f.sum)')
s=s.replace('fetched < 2 || fetched > readers','fetched != 2')
b.write_text(s)
