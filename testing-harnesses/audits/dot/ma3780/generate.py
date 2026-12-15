import sys,subprocess
from pathlib import Path
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/'ma3764/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (t *nsTable) readPage(')
j=s.index('// check validates every page',i)
p=s[i:j]
old='''	if len(buf) < 12 || crc32.Checksum(buf[:len(buf)-4], castagnoliTable) != binary.LittleEndian.Uint32(buf[len(buf)-4:]) {
		return nil, errNSCorrupt
	}
	var next []byte
	if i+1 < t.pages() {
		next = t.firstKey(i + 1)
	}
	if err := nsValidatePage(buf, t.firstKey(i), next); err != nil {
		return nil, err
	}
	return buf, nil
}'''
assert p.count(old)==1
p=p.replace(old,'''	if err:=t.checkPageBytes(i,buf);err!=nil{return nil,err}
	return buf,nil
}

func (t *nsTable) checkPageBytes(i int,buf []byte) error {
	if len(buf)<12||crc32.Checksum(buf[:len(buf)-4],castagnoliTable)!=binary.LittleEndian.Uint32(buf[len(buf)-4:]){
		return errNSCorrupt
	}
	var next []byte
	if i+1<t.pages(){next=t.firstKey(i+1)}
	return nsValidatePage(buf,t.firstKey(i),next)
}''')
s=s[:i]+p+s[j:]
old='''	if total[0] != obj.dir.Rows || total[1] != hist.dir.Rows {'''
assert s.count(old)==1
s=s.replace(old,'''	return g.checkPageTotals(total,count)
}

func (g *nsGen) checkPageTotals(total [2]int,count map[string]int) error {
	if total[0] != g.meta.Obj.Rows || total[1] != g.meta.Hist.Rows {''')
i=s.index('func (g *nsGen) ma3764Verify(')
j=s.index('func (s *Store) nsAdopt(',i)
p=s[i:j]
p=p.replace('ma3764Verify','verifyAndCheckUncached',1)
start=p.index('			if len(buf)<12||')
end=p.index('			if content==nil{',start)
p=p[:start]+'''			content=t.checkPageBytes(i,buf)
'''+p[end:]
start=p.index('	if rows[0]!=obj.dir.Rows')
p=p[:start]+'''	return g.checkPageTotals(rows,count)
}

'''
s=s[:i]+p+s[j:]
old='''if ma3764On && g.cache!=nil && g.cache.limit==0 {
			ma3764Hits.Add(1)
			fileErr=g.ma3764Verify()'''
assert s.count(old)==1
s=s.replace(old,'''if g.cache!=nil && g.cache.limit==0 {
			fileErr=g.verifyAndCheckUncached()''')
assert "ma3764" not in s
b.write_text(s)
