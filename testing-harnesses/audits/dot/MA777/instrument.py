from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func (s *Store) readSnapshotFrameStat(');b=s.index('// deleteSnapshot',a)
old=s[a:b].replace('data, err = readBoundedFile(path, maxSnapshotPayload+snapshotHeaderSize+4)','''if ma777Hint {
			data,err=ma777ReadHint(path,fi,maxSnapshotPayload+snapshotHeaderSize+4)
		} else {
			data, err = readBoundedFile(path, maxSnapshotPayload+snapshotHeaderSize+4)
		}''')
new='''var ma777Hint bool

func ma777ReadHint(path string,info os.FileInfo,limit int64)([]byte,error){
	hint:=info.Size()
	if !info.Mode().IsRegular()||hint<16<<10||hint>4<<20||hint>=limit {
		return readBoundedFile(path,limit)
	}
	f,err:=os.Open(path)
	if err!=nil{return nil,err}
	defer f.Close()
	body:=make([]byte,int(hint)+1)
	n:=0
	for n<len(body) {
		k,e:=f.Read(body[n:])
		n+=k
		if e==io.EOF{return body[:n],nil}
		if e!=nil{return body[:n],e}
	}
	// If the hint was stale or rounded, retain the same one-extra-byte limit.
	tail,e:=io.ReadAll(io.LimitReader(f,limit+1-int64(n)))
	return append(body[:n],tail...),e
}

'''
assert old!=s[a:b]
p.unlink();p.write_text(s[:a]+new+old+s[b:])
