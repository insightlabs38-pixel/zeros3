from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text();d=Path(sys.argv[2])
def sub(x,y):
 global p
 assert p.count(x)==1,(x,p.count(x))
 p=p.replace(x,y)
sub('''\tpieces []ociPiece
}

// ociSet''','''    pieces []ociPiece
    local *os.File // private decoded fallback only, never serialized
}

// ociSet''')
sub('''func (c *ociClient) stream(ctx context.Context, f *ociFile, off, end int64, w io.Writer) error {
\tif f.how == ociInline {''','''func (c *ociClient) stream(ctx context.Context, f *ociFile, off, end int64, w io.Writer) error {
    if f.local!=nil{
        if off<0||end<off||end>f.size{return errOCISet}
        if err:=ctx.Err();err!=nil{return err}
        n,err:=io.Copy(w,io.NewSectionReader(f.local,off,end-off))
        if err==nil&&n!=end-off{err=io.ErrUnexpectedEOF}
        return err
    }
    if f.how == ociInline {''')
sub('''\tif f.how == ociInline {
\t\treturn r, nil
\t}
\tat, small''','''    if f.how==ociInline||f.local!=nil{return r,nil}
    at, small''')
sub('''\tif r.f.how == ociInline {
\t\tif n = copy''','''    if r.f.local!=nil{return r.f.local.ReadAt(b,off)}
    if r.f.how==ociInline{
        if n=copy''')
sub('''func (c *ociClient) rootfs(ctx context.Context, gen uint64, doc *ociDoc) (map[string]*ociNode, error) {
\tout := map[string]*ociNode{}''','''func (c *ociClient) rootfs(ctx context.Context, gen uint64, doc *ociDoc) (out map[string]*ociNode,err error){
    out=map[string]*ociNode{}
    var spooled []*ociFile
    defer func(){
        if err!=nil{for _,f:=range spooled{f.closeLocal()};return}
        live:=map[*ociFile]bool{}
        for _,n:=range out{live[n.layer]=true}
        for _,f:=range spooled{if !live[f]{f.closeLocal()}}
    }()''')
sub('''\t\t\t\t} else {
\t\t\t\t\tf, err = c.inflate(ctx, f)
\t\t\t\t}
\t\t\t\tif err != nil {''','''                } else {
                    f,err=c.inflateGzipSpool(ctx,f,sum)
                }
                if err==nil && f.local!=nil{spooled=append(spooled,f)}
                if err != nil {''')
# Preserve raw descriptor size check for both unconverted paths.
sub('''\t\t\t\t} else if l.MediaType == "application/vnd.oci.image.layer.v1.tar+zstd"''','''                } else if f.size!=l.Size{
                    return nil,errRepMismatch
                } else if l.MediaType == "application/vnd.oci.image.layer.v1.tar+zstd"''')
sub('''\tfiles, err := c.rootfs(ctx, ix.gen, doc)
\tif err != nil {
\t\treturn err
\t}
\tif cmd == "cat" {''','''    files,err:=c.rootfs(ctx,ix.gen,doc)
    if err!=nil{return err}
    defer closeOCILocalLayers(files)
    if cmd=="cat"{''')
a=p.index('func (c *ociClient) inflateZstd(');b=p.index('// ociLookup',a)
p=p[:a]+'''func (c *ociClient) inflateZstd(ctx context.Context,f *ociFile,compressed,diff [32]byte)(*ociFile,error){
    return c.inflateSpool(ctx,f,compressed,&diff,true)
}

func (f *ociFile) closeLocal(){
    if f==nil||f.local==nil{return}
    name:=f.local.Name();f.local.Close();os.Remove(name);f.local=nil
}
func closeOCILocalLayers(files map[string]*ociNode){
    seen:=map[*ociFile]bool{}
    for _,n:=range files{if !seen[n.layer]{seen[n.layer]=true;n.layer.closeLocal()}}
}
func (c *ociClient) inflateGzipSpool(ctx context.Context,f *ociFile,compressed [32]byte)(*ociFile,error){
    if f.size<64<<10{return c.inflate(ctx,f)}
    return c.inflateSpool(ctx,f,compressed,nil,false)
}
const ociSpoolDecodedLimit=256<<20
type ociSpoolLimit struct{w io.Writer;n int64}
func (w *ociSpoolLimit) Write(b []byte)(int,error){
    if int64(len(b))>ociSpoolDecodedLimit-w.n{return 0,errRepLimit}
    n,e:=w.w.Write(b);w.n+=int64(n);return n,e
}

// The exact accepted1596 raw digest and configuration DiffID are both
// checked before the decoded Zstd file can be seen by the image view.
func (c *ociClient) inflateSpool(ctx context.Context,f *ociFile,compressed [32]byte,diff *[32]byte,zstd bool)(out *ociFile,err error){
    if f.size<0||f.size>ociSpoolDecodedLimit{return nil,errRepLimit}
    if err:=ctx.Err();err!=nil{return nil,err}
    tmp,e:=os.CreateTemp(c.cfg.Dir,"decoded-layer-*.tmp");if e!=nil{return nil,e}
    defer func(){if err!=nil{tmp.Close();os.Remove(tmp.Name())}}()
    pr,pw:=io.Pipe()
    done:=make(chan error,1);wire:=sha256.New()
    go func(){e:=c.stream(ctx,f,0,f.size,io.MultiWriter(pw,wire));pw.CloseWithError(e);done<-e}()
    decoded:=sha256.New();dst:=&ociSpoolLimit{w:io.MultiWriter(tmp,decoded)}
    if zstd{
        lim:=repZSDefaultLimits()
        lim.MaxFrameDecoded,lim.MaxTotalDecoded,lim.MaxIRBytes=ociSpoolDecodedLimit,ociSpoolDecodedLimit,ociSpoolDecodedLimit
        x,e:=repZSParse(&zstdProjectionReader{ctx:ctx,input:pr},dst,nil,repZSOptions{repZSLimits:lim})
        err=e
        if err==nil&&(x.Stats.TotalBytes!=f.size||x.Stats.PlainBytes!=dst.n){err=errRepMismatch}
    }else{
        z,e:=gzip.NewReader(pr);err=e
        if err==nil{_,err=io.Copy(dst,z);err=cmp.Or(err,z.Close())}
    }
    pr.CloseWithError(err);send:=<-done
    if err=cmp.Or(err,send,ctx.Err());err!=nil{return nil,err}
    if [32]byte(wire.Sum(nil))!=compressed||diff!=nil&&[32]byte(decoded.Sum(nil))!=*diff{return nil,errRepMismatch}
    return &ociFile{path:f.path,size:dst.n,local:tmp},nil
}

'''+p[b:]
(d/'candidate.go').write_text(p)
