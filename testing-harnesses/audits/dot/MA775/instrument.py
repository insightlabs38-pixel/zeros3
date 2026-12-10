from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
i=s.index('func verifyMetadataArchive(');j=s.index('func (s *Store) verifyMetadataPages(',i)
a=s[i:j]
old='''		body := make([]byte, p.size)
		_, err := f.ReadAt(body, p.at)'''
new='''		var body []byte
		if ma775Scratch {
			body = frame[:p.size:p.size]
		} else {
			body = make([]byte, p.size)
		}
		_, err := f.ReadAt(body, p.at)'''
assert a.count(old)==1
p.unlink();p.write_text(s[:i]+'var ma775Scratch bool\n\n'+a.replace(old,new)+s[j:])
