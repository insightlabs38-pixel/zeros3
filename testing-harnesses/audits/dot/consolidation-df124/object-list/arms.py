from pathlib import Path
import sys
mode,file=sys.argv[1:]
p=Path(file);s=p.read_text()
i=s.index('func (s *Store) ListObjectsV2(')
j=s.index('// 8. AWS SigV4',i)
f=s[i:j]
def put(a,b):
 global f
 assert f.count(a)==1,a
 f=f.replace(a,b,1)
if mode=='stable':
 put('var lastGroup, last []byte','var lastGroup, last string')
 put('haveGroup && bytes.Equal(cp, lastGroup)','haveGroup && bytes.Equal(cp, []byte(lastGroup))')
 put('''				page.commonPrefixes = append(page.commonPrefixes, string(cp))
				lastGroup = append(lastGroup[:0], cp...)''','''				lastGroup = string(cp)
				page.commonPrefixes = append(page.commonPrefixes, lastGroup)''')
 put('last = append(last[:0], cp...)','last = lastGroup')
 put('last = append(last[:0], key...)','last = k')
 put('page.lastConsumedKey = string(last)','page.lastConsumedKey = last')
elif mode=='presize':
 put('if _, ok := s.buckets[bucket]; !ok {','b, ok := s.buckets[bucket]\n\tif !ok {')
 put('view, release, err := s.nsObjectView(from)','''capacity := 0
	if prefix == "" && delimiter == "" && startAfterKey == "" && maxKeys >= 128 {
		capacity = min(maxKeys, b.count, 1000)
	}
	view, release, err := s.nsObjectView(from)''')
 put('page.contents = append(page.contents, listedObject{key: k, entry: entry})','''if page.contents == nil && capacity >= 128 {
			page.contents = make([]listedObject, 0, capacity)
		}
		page.contents = append(page.contents, listedObject{key: k, entry: entry})''')
elif mode=='zero':
 put('	view, release, err := s.nsObjectView(from)','''	if maxKeys <= 0 {
		err := s.ns.damaged
		s.mu.Unlock()
		return page, err
	}
	view, release, err := s.nsObjectView(from)''')
 put('\tif maxKeys <= 0 {\n\t\treturn page, nil\n\t}\n','')
else:raise SystemExit(mode)
p.write_text(s[:i]+f+s[j:])
