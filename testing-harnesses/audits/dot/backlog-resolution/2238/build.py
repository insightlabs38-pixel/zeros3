from pathlib import Path
d=Path(__file__).parent
base=Path('/tmp/zs-resume/studies/2186/final/zeros3.go').read_text()
s=base
at=s.index('type ExpProvenance struct {')
s=s[:at]+s[at:].replace('type ExpProvenance struct {','type ExpProvenance struct {\n LayerScan uint8 `json:"layer_scan_version,omitempty"` // absent: original raw tar/gzip scan; 2: native standard zstd added',1)
a=s.index('func expLayers(');b=s.index('// ---- build caches',a)
old=s[a:b]
helper='''// expScanZstdLayer verifies the complete frame stream before emitting any
// per-file content hashes. Limits or unsupported dictionary/format features
// are unread, not partial evidence; malformed data is an error.
func expScanZstdLayer(r io.Reader, fn func([32]byte)) (bool,error) {
 pr,pw:=io.Pipe();done:=make(chan error,1)
 go func(){_,e:=repZSDecodePlain(r,pw,repZstdLimits());pw.CloseWithError(e);done<-e}()
 tr:=tar.NewReader(pr);found:=map[[32]byte]bool{}
 var scanErr error
 for {
  h,e:=tr.Next()
  if e==io.EOF{break};if e!=nil{scanErr=e;break}
  if h.Typeflag!=tar.TypeReg||h.Size==0{continue}
  hash:=sha256.New();n,e:=io.Copy(hash,tr);if e!=nil||n!=h.Size{scanErr=cmp.Or(e,io.ErrUnexpectedEOF);break}
  found[[32]byte(hash.Sum(nil))]=true
 }
 if scanErr==nil{_,scanErr=io.Copy(io.Discard,pr)}
 pr.CloseWithError(scanErr);decodeErr:=<-done
 if errors.Is(decodeErr,repZSErrUnsupported)||errors.Is(decodeErr,repZSErrLimit){return false,nil}
 if e:=cmp.Or(scanErr,decodeErr);e!=nil{return false,e}
 for h:=range found{fn(h)}
 return true,nil
}

'''
p=old.replace('func expLayers(files *ckFiles, blobs map[string]*expBlob, fn func(sum [32]byte)) (unread int, err error) {','''func expLayers(files *ckFiles, blobs map[string]*expBlob, fn func(sum [32]byte)) (unread int, err error) {
 return expLayersMode(files,blobs,fn,false)
}
func expLayersMode(files *ckFiles, blobs map[string]*expBlob, fn func(sum [32]byte), zstd bool) (unread int, err error) {''')
needle='''\t\tdefault:
\t\t\tf.Close()
\t\t\tunread++
\t\t\tcontinue
'''
assert needle in p
p=p.replace(needle,'''        case zstd && strings.HasSuffix(mt,"+zstd"):
            ok,e:=expScanZstdLayer(r,fn)
            f.Close()
            if e!=nil{return unread,fmt.Errorf("layer %s: %w",d,e)}
            if !ok{unread++}
            continue
'''+needle,1)
s=s[:a]+helper+p+s[b:]
a=s.index('func expProvenance(');b=s.index('// expProvenanceOf',a)
p=s[a:b]
p=p.replace('func expProvenance(x *ExperimentRecord, lists func(member string) ([]byte, error), open func(member string) (*ckFiles, []expFile, error)) error {','''func expProvenance(x *ExperimentRecord, lists func(member string) ([]byte, error), open func(member string) (*ckFiles, []expFile, error)) error {
 return expProvenanceMode(x,lists,open,nil)
}
func expProvenanceMode(x *ExperimentRecord, lists func(member string) ([]byte, error), open func(member string) (*ckFiles, []expFile, error), historical map[string]uint8) error {''')
p=p.replace('role := x.role(p.Member)','''role := x.role(p.Member)
 mode:=historical[p.Member]
 if mode!=0&&mode!=2{return expErr("member %s: unknown provenance layer scan %d",p.Member,mode)}''')
p=p.replace('found = map[[32]byte]bool{}\n\t\t\t\t\tif unread, err = expLayers(files, blobs, func(sum [32]byte) { found[sum] = true }); err != nil {','''found = map[[32]byte]bool{}
                    if historical==nil{
                        for _,b:=range blobs{if b.path!=""&&b.recipe==""&&strings.HasSuffix(b.desc.MediaType,"+zstd"){mode=2;break}}
                    }
                    pv.LayerScan=mode
                    if unread, err = expLayersMode(files, blobs, func(sum [32]byte) { found[sum] = true },mode==2); err != nil {''')
assert 'expLayersMode(files, blobs' in p
s=s[:a]+p+s[b:]
a=s.index('func expProvenanceAgain(');b=s.index('// captureExpAt',a)
p=s[a:b]
p=p.replace('problems := map[string]string{}\n\tif err := expProvenance(&y, lists, open); err != nil {','''problems := map[string]string{}
 historical:=map[string]uint8{}
 for _,p:=range x.Parts{if p.Provenance!=nil{historical[p.Member]=p.Provenance.LayerScan}}
 if err := expProvenanceMode(&y, lists, open,historical); err != nil {''')
assert 'expProvenanceMode(&y' in p
s=s[:a]+p+s[b:]
(d/'modified.go').write_text(s)
