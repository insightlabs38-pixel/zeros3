from pathlib import Path
d=Path(__file__).parent;p=d/'source'/'zeros3.go';s=p.read_text()
src=(d.parent/'ma783'/'linear.go.txt').read_text()
a=src.index('type ma783Sum struct')
src=src[a:].replace('ma783','ma785')
i=src.index('func ma785Linear(');j=src.index(' root:=',i)
src=src[:i]+'''func ma785Linear(f *os.File,gen *nsGen,infoSize,limit int64,end [metadataArchiveFooter]byte,raw []byte)(metadataArchiveReport,error){
 report:=metadataArchiveReport{Bytes:infoSize}
 var e error
 reject:=errors.New("not admitted to linear archive scan")
'''+src[j:]
src=src.replace(' raw:=make([]byte,metaPageLimit)\n','').replace(' for at:=int64(len(magic));at<limit;{',' for at:=int64(len(metadataArchiveMagic));at<limit;{').replace('  h:=sha256.Sum256(body)','  if leaves==0 && body[4]!=0{return report,reject}\n  h:=sha256.Sum256(body)')
assert 'magic' not in src and 'raw:=make' not in src
a=s.index('func verifyMetadataArchive(');b=s.index('func (s *Store) verifyMetadataPages(',a)
body=s[a:b]
old='	frame := make([]byte, metaPageLimit)\n'
assert body.count(old)==1
body=body.replace(old,'')
mark='	type location struct {'
assert body.count(mark)==1
body=body.replace(mark,'''	frame := make([]byte, metaPageLimit)
	if ma785Enabled {
		if r, e := ma785Linear(f,gen,info.Size(),limit,end,frame); e==nil {
			return r,nil
		}
		ma785Fallbacks.Add(1)
	}
'''+mark)
p.unlink();p.write_text(s[:a]+'var ma785Enabled bool\nvar ma785Fallbacks atomic.Int64\n\n'+src+'\n'+body+s[b:])
