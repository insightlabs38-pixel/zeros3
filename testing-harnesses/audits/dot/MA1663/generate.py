from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) ListObjectsV2(');b=s.index('// 8. AWS SigV4',a)
q=s[a:b];o=q
q=q.replace('if _, ok := s.buckets[bucket]; !ok {','be, ok := s.buckets[bucket]\n\tif !ok {')
q=q.replace('view, release, err := s.nsObjectView(from)','''n := 0
	if ma1663List&1!=0 && prefix=="" && delimiter=="" && startAfterKey=="" && maxKeys>0 {
		n=min(1000,maxKeys,be.count)
	}
	view, release, err := s.nsObjectView(from)''')
q=q.replace('var lastGroup, last []byte','''if n>0 {page.contents=make([]listedObject,0,n)}
	var lastGroup, last []byte
	var lastKey string''')
q=q.replace('page.commonPrefixes = append(page.commonPrefixes, string(cp))','group := string(cp)\n\t\t\t\tpage.commonPrefixes = append(page.commonPrefixes, group)')
q=q.replace('last = append(last[:0], cp...)','if ma1663List&2!=0 {lastKey=group} else {last=append(last[:0],cp...)}')
q=q.replace('last = append(last[:0], key...)','if ma1663List&2!=0 {lastKey=k} else {last=append(last[:0],key...)}')
q=q.replace('page.lastConsumedKey = string(last)','if ma1663List&2!=0 {page.lastConsumedKey=lastKey} else {page.lastConsumedKey=string(last)}')
assert q.count('ma1663List')==4 and q!=o
s=s[:a]+'var ma1663List int\n\n'+q+s[b:]
p.write_text(s)
