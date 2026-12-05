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
    if mode.endswith("16"):
        cur=cur.replace('32 << 10','16 << 10',1)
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
