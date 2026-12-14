from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) authorityStorage(")
b=s.index("\n}\n",a)+3
w=s[a:b]
old="""	for _, sum := range files {
		st.RecordFileBytes += s.authRecordBytes(sum)
	}
	for _, id := range rr.AuthOrphans {
		sum, _ := decodeHexSHA256(id)
		st.OrphanFileBytes += s.authRecordBytes(sum)
	}"""
new="""	var sizes []int64
	if ma2972Share.Load() && len(files)!=0 {
		sizes=make([]int64,len(files))
	}
	for i, sum := range files {
		n:=s.authRecordBytes(sum)
		st.RecordFileBytes += n
		if sizes!=nil {sizes[i]=n}
	}
	nextSize:=func(sum [32]byte, cursor *int) int64 {
		if sizes!=nil {
			for *cursor<len(files) && bytes.Compare(files[*cursor][:],sum[:])<0 { *cursor++ }
			if *cursor<len(files) && files[*cursor]==sum { return sizes[*cursor] }
		}
		return s.authRecordBytes(sum)
	}
	cursor:=0
	for _, id := range rr.AuthOrphans {
		sum, _ := decodeHexSHA256(id)
		st.OrphanFileBytes += nextSize(sum,&cursor)
	}
	cursor=0"""
assert w.count(old)==1
w=w.replace(old,new,1)
old="recordBytes := s.authRecordBytes(sum)"
assert w.count(old)==1
w=w.replace(old,"recordBytes := nextSize(sum,&cursor)")
Path(sys.argv[2]).write_text(s[:a]+"var ma2972Share atomic.Bool\n\n"+w+s[b:])
