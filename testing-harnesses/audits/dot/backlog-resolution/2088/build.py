from pathlib import Path
import subprocess,tempfile
d=Path(__file__).parent;p=Path('/tmp/zs-base219/zeros3.go');a=p.read_text();s=a
old='// cpIndexLines makes a sample of each line that is not empty: the part json (.jsonl, .ndjson) or txt, without its line end.'
assert s.count(old)==1
new='''// A sparse tar member's logical body is not a contiguous physical range.
// The incumbent scanner remains the fallback for that geometry.
var errCPStreamSparse = errors.New("corpus tar: sparse member requires sequential scanner")

// cpIndexTarStream hashes normal sorted samples as they pass, without
// retaining their bodies. A noncanonical part order needs one read of
// that sample's immutable ranges in sorted order, not a retained body.
func cpIndexTarStream(it *cpItem, rd io.ReaderAt, r io.Reader) ([]*cpRec, error) {
	cr := &countReader{r:r}
	tr := tar.NewReader(cr)
	var out []*cpRec
	var cur *cpRec
	h := sha256.New()
	buf := make([]byte, 32<<10)
	ordered := true
	start := func() { h.Reset(); h.Write([]byte(corpusSampleV)); ordered = true }
	flush := func() error {
		if cur == nil { return nil }
		if !ordered {
			slices.SortFunc(cur.parts, func(a,b cpPart) int {return strings.Compare(a.name,b.name)})
			start()
			for i,p := range cur.parts {
				if i > 0 && cur.parts[i-1].name == p.name {return cpErr("%s: sample %q has part %q twice", it.Path, cur.key, p.name)}
				fmt.Fprintf(h,"%s\\n%d\\n",p.name,p.n)
				n,err:=io.CopyBuffer(h,io.NewSectionReader(rd,p.off,p.n),buf)
				if err!=nil || n!=p.n {return fmt.Errorf("%s: sample %s: %w",it.Path,cur.key,cmp.Or(err,io.ErrUnexpectedEOF))}
			}
		}
		h.Sum(cur.id[:0])
		out=append(out,cur);cur=nil
		return nil
	}
	for {
		th,err:=tr.Next()
		if err==io.EOF{break}
		if err!=nil{return nil,cpErr("%s is no tar: %v",it.Path,err)}
		if th.Typeflag==tar.TypeGNUSparse {return nil,errCPStreamSparse}
		for k:= range th.PAXRecords {if strings.HasPrefix(k,"GNU.sparse.") {return nil,errCPStreamSparse}}
		if th.Typeflag!=tar.TypeReg && th.Typeflag!=tar.TypeRegA || cpMetaName.MatchString(th.Name){continue}
		key,ext,ok:=cpKey(th.Name);if !ok {continue}
		if cur!=nil && cur.key!=key {if err:=flush();err!=nil{return nil,err}}
		if cur==nil {cur=&cpRec{key:key,at:it.Path};start()}
		if len(cur.parts)>=corpusPartsMax{return nil,cpErr("%s: sample %q has more than %d parts",it.Path,key,corpusPartsMax)}
		if n:=len(cur.parts); n>0 && cur.parts[n-1].name>=ext {ordered=false}
		at:=cr.n
		if th.Size<0 || at>it.Size || th.Size>it.Size-at {return nil,cpErr("%s: %s: %v",it.Path,th.Name,io.ErrUnexpectedEOF)}
		var dest io.Writer=io.Discard
		if ordered {fmt.Fprintf(h,"%s\\n%d\\n",ext,th.Size);dest=h}
		n,err:=io.CopyBuffer(dest,tr,buf)
		if err!=nil||n!=th.Size{return nil,cpErr("%s: %s: %v",it.Path,th.Name,cmp.Or(err,io.ErrUnexpectedEOF))}
		cur.parts=append(cur.parts,cpPart{ext,it,at,th.Size})
	}
	if err:=flush();err!=nil{return nil,err}
	return out,nil
}

'''+old
s=s.replace(old,new,1)
old='''	if mode == "tar" {
		recs, err = cpIndexTar(it, src)
	} else {'''
new='''	if mode == "tar" {
		recs, err = cpIndexTarStream(it, rd, src)
		if errors.Is(err, errCPStreamSparse) {
			h.Reset()
			src = io.TeeReader(io.NewSectionReader(rd, 0, it.Size), h)
			recs, err = cpIndexTar(it, src)
		}
	} else {'''
assert s.count(old)==1;s=s.replace(old,new,1)
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/"zeros3.go";q.write_text(s);subprocess.run(["gofmt","-w",str(q)],check=True)
 a=subprocess.run(["diff","-u","--label","a/zeros3.go","--label","b/zeros3.go",str(p),str(q)],capture_output=True)
 assert a.returncode==1;(d/"native.patch").write_bytes(a.stdout)
