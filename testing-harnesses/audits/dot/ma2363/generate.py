from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
start=s.index('// offloadObject uploads one group');z=s.index('// checkRemoteStub proves',start);q=s[start:z]
def sub(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
sub('// offloadObject uploads one group','''var ma2363Mode atomic.Uint32
var ma2363Prepared atomic.Uint64

// offloadObject uploads one group''')
a=q.index('\t// The object\'s SHA-256');b=q.index('\n\tfireTestHook(hookRemoteAfterUpload)',a)
old=q[a:b]
new='''	// The single-PUT snapshot has a known key and remains capped. Validate
	// the exact bytes to upload, not a second view of the source file.
	var singleData []byte
	var singleReader *bytes.Reader
	var singleIdentity packIndexIdentity
	var singleReadIndex []byte
	var sum string
	key := "packs/" + g[0].info.id + packFileSuffix
	if ma2363Mode.Load() == 1 && len(g) == 1 && size <= 2<<20 {
		singleData = make([]byte, size)
		if _, err := io.ReadFull(readers[0], singleData); err != nil {return size,0,0,err}
		singleReader = bytes.NewReader(singleData)
		var err error
		singleIdentity,err=readPackIndexIdentity(singleReader,size)
		if err!=nil{return size,0,0,err}
		singleReadIndex,err=buildRemoteReadIndex(singleReader,size,g[0].info.id,0)
		if err!=nil{return size,0,0,err}
		h:=sha256.Sum256(singleData)
		sum=hex.EncodeToString(h[:])
		ma2363Prepared.Add(1)
	} else {
		h := sha256.New()
		if _, err := io.Copy(h, io.MultiReader(readers...)); err != nil {return size, 0, 0, err}
		sum = hex.EncodeToString(h.Sum(nil))
		if len(g) > 1 {key = "bundles/" + sum + remoteBundleSuffix}
		for _, r := range readers {r.(io.Seeker).Seek(0, io.SeekStart)}
	}
	fireTestHook(hookRemoteBeforeUpload)
	if singleReader!=nil {
		if _,err:=rs.put(ctx,key,"",singleData);err!=nil{return size,0,0,err}
	}else if err := rs.upload(ctx, key, io.MultiReader(readers...), size); err != nil {
		return size, 0, 0, err
	}'''
q=q[:a]+new+q[b:]
a=q.index('\t\tid, err := readPackIndexIdentity(files[i]')
b=q.index('\n\t\tif !remoteReadIndexBuild',a)
q=q[:a]+'''        var src io.ReaderAt=files[i]
        id,ri:=singleIdentity,singleReadIndex
        if singleReader!=nil{
            src=singleReader
        }else{
            var err error
            id,err=readPackIndexIdentity(src,m.info.size)
            if err!=nil{return size,size,stubs,err}
            ri,err=buildRemoteReadIndex(src,m.info.size,m.info.id,members[i].Offset)
            if err!=nil{return size,size,stubs,err}
        }'''+q[b:]
sub('writeRemoteStub(tierTmpDir(s.root, tierCold), files[i], side, ri)','writeRemoteStub(tierTmpDir(s.root, tierCold), src, side, ri)')
sub('func writeRemoteStub(tmpDir string, src *os.File','func writeRemoteStub(tmpDir string, src io.ReaderAt')
p.write_text(s[:start]+q+s[z:])
