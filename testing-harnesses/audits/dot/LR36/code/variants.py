#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
if mode!='stock':
    a=s.index('func openAuthSimilarityRun(src io.ReaderAt')
    start=s.index('\tvar header',a)
    end=s.index('\t// Validate bounded contiguous postings',start)
    prefix=s[start:end].replace('64<<10','authSimilarityCursorBuffer')
    assert 'newSection' not in prefix and 'bucket directory end' in prefix
    begin='''func openAuthSimilarityRunCursor(src io.ReaderAt,size int64,generation uint64,desc authSimilarityStageRun)(*authSimilarityRunCursor,error) {
'''+prefix+'''
	if r.generation!=generation||r.count!=desc.Postings{
		return nil,errors.New("similarity compaction input differs from its descriptor")
	}
	return &authSimilarityRunCursor{run:r,reader:reader,crc:crc,digest:sha,desc:desc},nil
}

'''
    cur=Path("code/cursor.go.txt").read_text()
    if "16" in mode:
        cur=cur.replace('32 << 10','16 << 10',1)
    if "fast" in mode:
        old='if ok{x.heads[i]=row}else{x.used--}'
        assert cur.count(old)==1
        cur=cur.replace(old,'''if ok{
		x.heads[i]=row
		// With one nonempty input the current winner cannot change.
		if x.used==1{return}
	}else{x.used--}''')
    if "compact" in mode:
        old=', directory: make([]uint32, (int(layout.base)-layout.header)/4)}'
        assert begin.count(old)==1
        begin=begin.replace(old,''' }
	dirLen := (int(layout.base)-layout.header)/4
	var spans []authSimilarityCursorBucket
	if count*8<uint64(dirLen)*4{
		// A file with few postings has at most one occupied bucket
		// per posting, even if it uses the legacy 16-bit directory.
		spans=make([]authSimilarityCursorBucket,0,int(count))
	}else{r.directory=make([]uint32,dirLen)}
''')
        begin=begin.replace('len(r.directory)','dirLen')
        old='r.directory[i], prev = off, off'
        assert begin.count(old)==1
        begin=begin.replace(old,'''if spans!=nil{
				if off>prev{spans=append(spans,authSimilarityCursorBucket{uint32(i-1),off})}
			}else{r.directory[i]=off}
			prev=off''')
        begin=begin.replace('run:r,reader:reader','run:r,spans:spans,reader:reader')
        cur=cur.replace('type authSimilarityRunCursor struct {','''type authSimilarityCursorBucket struct{bucket,end uint32}

type authSimilarityRunCursor struct {
	spans []authSimilarityCursorBucket''')
        old='for c.position==r.directory[c.bucket+1]{c.bucket++}'
        assert cur.count(old)==1
        cur=cur.replace(old,'''var start uint32
	var bucket int
	if c.spans!=nil{
		for c.position==c.spans[c.bucket].end{c.bucket++}
		bucket=int(c.spans[c.bucket].bucket)
		if c.bucket>0 {start=c.spans[c.bucket-1].end}
	}else{
		for c.position==r.directory[c.bucket+1]{c.bucket++}
		bucket,start=c.bucket,r.directory[c.bucket]
	}''')
        cur=cur.replace('c.position>r.directory[c.bucket]', 'c.position>start')
        cur=cur.replace('uint64(c.bucket)<<(64-r.prefix)','uint64(bucket)<<(64-r.prefix)')
    p=s.index('type authSimilarityRun struct')
    s=s[:p]+begin+cur+'\n'+s[p:]
    a=s.index('func compactAuthSimilarityTail(')
    b=s.index('\n\tfor _, desc := range tail {\n\t\tif err := os.Remove',a)
    p=s.index('\tentries := make([]authSimilarityEntry, 0, count)',a)
    orig=s[p:b]
    tree=str(mode.startswith('tree') or 'tree' in mode).lower()
    if mode.startswith("guard"):
        i=orig.index('\n\tif err != nil {\n\t\treturn err\n\t}',orig.index('merged, err :='))
        branch=orig[:i].replace('merged, err :=','merged, err =')
        body='''	var merged authSimilarityStageRun
	var err error
	if count >= 128<<10 && count <= authSimilarityPostingBatch {
		merged,err=writeAuthSimilarityCursorRun(stage,report.Generation,tail,count,'''+tree+''')
	} else {
'''+branch+'''
	}
	if err != nil { return err }
'''
    else:
        body='''	merged,err:=writeAuthSimilarityCursorRun(stage,report.Generation,tail,count,'''+tree+''')
	if err!=nil{return err}
'''
    s=s[:p]+body+s[b:]
Path(sys.argv[2]).write_text(s)
