from pathlib import Path
import difflib
base=Path('/tmp/zs-base223/zeros3.go').read_text()
ref=Path('/tmp/zs-resume/studies/2180/regression_test.go').read_text()
helper=ref[ref.index('type zstdPlainStats2180'):ref.index('func TestBacklogStreamingDecodeOnlyZstd2180')]
helper=helper.replace('zstdPlainStats2180','repZSPlainStats').replace('zstdPlain2180','repZSDecodePlain').replace('\tstdFrames := 0\n','').replace(' && stdFrames > 0','').replace('\t\tstdFrames++\n','')
helper='// repZSDecodePlain consumes a dictionary-free standard stream without generating\n// reconstruction IR. Existing native block decoding, history and configured\n// bounds are preserved. The caller owns the output publication/digest boundary.\n'+helper
i=base.rfind('// Port source:',0,base.index('func repZSParse('));s=base[:i]+helper+'\n'+base[i:]
a='''	atomic.AddInt64(&f.stats.BlobPuts, 1)
	if r.ContentLength > f.cfg.MaxBlob {
		http.Error(w, "blob too large", http.StatusRequestEntityTooLarge)
		return
	}
	tmp, err := os.CreateTemp'''
b='''	atomic.AddInt64(&f.stats.BlobPuts, 1)
	encoding:=strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Encoding")))
	coded:=encoding=="zstd"
	if encoding!=""&&encoding!="identity"&&!coded{http.Error(w,"unsupported content encoding",http.StatusUnsupportedMediaType);return}
	// The configured budget is logical CAS bytes. Allow bounded standard-frame
	// overhead for a compressed request while retaining a finite wire budget.
	want,wireLimit:=int64(-1),f.cfg.MaxBlob
	if coded{
		h:=r.Header.Values("X-Digest-SizeBytes")
		var e error
		if len(h)!=1{http.Error(w,"compressed blob requires one X-Digest-SizeBytes",http.StatusBadRequest);return}
		want,e=strconv.ParseInt(h[0],10,64)
		if e!=nil||want<0{http.Error(w,"invalid uncompressed size",http.StatusBadRequest);return}
		if want>f.cfg.MaxBlob{http.Error(w,"blob too large",http.StatusRequestEntityTooLarge);return}
		extra:=max(wireLimit/128,int64(1<<20))
		wireLimit=min(wireLimit,math.MaxInt64-extra-1)+extra
	}
	if r.ContentLength > wireLimit {
		http.Error(w, "blob too large", http.StatusRequestEntityTooLarge)
		return
	}
	tmp, err := os.CreateTemp'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(r.Body, f.cfg.MaxBlob+1))
	if err != nil || n > f.cfg.MaxBlob || r.ContentLength >= 0 && n != r.ContentLength {
		http.Error(w, "the blob did not arrive whole", http.StatusBadRequest)
		return
	}'''
b='''	h := sha256.New()
	var n int64
	out:=io.MultiWriter(tmp,h)
	if coded {
		lim:=repZSDefaultLimits()
		lim.MaxFrameDecoded,lim.MaxTotalDecoded=max(want,1),max(want,1)
		st,e:=repZSDecodePlain(io.LimitReader(r.Body,wireLimit+1),out,lim)
		n,err=st.written,e
		if err!=nil||n!=want||st.read>wireLimit||r.ContentLength>=0&&st.read!=r.ContentLength{
			http.Error(w,"the compressed blob did not arrive whole",http.StatusBadRequest);return
		}
	}else{
		n,err=io.Copy(out,io.LimitReader(r.Body,f.cfg.MaxBlob+1))
		if err!=nil||n>f.cfg.MaxBlob||r.ContentLength>=0&&n!=r.ContentLength{
			http.Error(w,"the blob did not arrive whole",http.StatusBadRequest);return
		}
	}'''
assert s.count(a)==1;s=s.replace(a,b)
d=Path('/tmp/zs-resume/studies/2186');(d/'modified.go').write_text(s)
