from pathlib import Path
p=Path(__file__).parent
base=Path('/tmp/zs-base215/zeros3.go').read_text()
original=Path('/tmp/zs-resume/studies/2053/regression_test.go').read_text()
start=original.index('type gitPhysicalSpan2053 struct')
end=original.index('func TestBacklogActualGitPhysicalRange2053')
# Native range planning keeps only selected spans and does not emit any
# bytes until the complete verified metadata geometry has been consumed.
helper='''type gitPhysicalReadSpan struct {
    off, n int64
    id [32]byte
    literal []byte
}

func gitPhysicalRangePlan(c *repCall, off,n int64) ([]gitPhysicalReadSpan,bool,error) {
    if off<0 || n<0 || off>c.Rep.Size || n>c.Rep.Size-off { return nil,false,nil }
    meta,pieces,err:=gitTable(c)
    if err!=nil{return nil,false,err}
    m:=&repGTmreader{b:meta}
    if m.byte()!=repGTmetaMagic{return nil,false,repGTcorrupt("recipe magic")}
    algo:=repGTAlgo(m.byte())
    if algo!=repGTSHA1&&algo!=repGTSHA256{return nil,false,repGTcorrupt("recipe algo")}
    ver,count:=m.uv(3),m.uv(1<<32)
    if m.err!=nil{return nil,false,m.err}
    if ver<2||count>uint64(len(pieces)){return nil,false,repGTcorrupt("recipe version/count")}
    end:=c.Rep.Size-int64(algo.Size())
    if end<12{return nil,false,repGTcorrupt("physical pack size")}
    // The original whole decoder computes the trailer over every byte.
    // Do not generate it from a partial read.
    if off>end||n>end-off{return nil,false,nil}
    sizes:=make(map[[32]byte]int64,len(pieces))
    for _,pc:=range pieces{
        if prior,ok:=sizes[pc.sha];ok&&prior!=pc.size{return nil,false,nil}
        sizes[pc.sha]=pc.size
    }
    var spans []gitPhysicalReadSpan
    add:=func(pos,sz int64, id [32]byte,literal []byte){
        if sz<=0||pos>=off+n||pos+sz<=off{return}
        if literal!=nil{literal=append([]byte(nil),literal...)}
        spans=append(spans,gitPhysicalReadSpan{pos,sz,id,literal})
    }
    var hdr [12]byte
    copy(hdr[:],"PACK")
    binary.BigEndian.PutUint32(hdr[4:],uint32(ver));binary.BigEndian.PutUint32(hdr[8:],uint32(count))
    add(0,12,[32]byte{},hdr[:])
    pos:=int64(12); pi:=0
    offsets:=make([]int64,0,min(count,1<<20))
    for i:=uint64(0);i<count;i++{
        b:=m.byte();kind,mode,zc:=b&7,int(b>>3)&1,(b>>4)&7
        if zc==7{_ = m.take(2)}else if zc>=4{return nil,false,repGTcorrupt("zlib header code")}
        var base []byte
        var baseScratch [32]byte
        switch kind {
        case 1,2,3,4:
        case repGTofsDelta:
            d:=m.uv(i)
            if m.err!=nil{return nil,false,m.err}
            if d==0||d>i{return nil,false,repGTcorrupt("OFS distance")}
            base=repGTencodeOfs(baseScratch[:0],uint64(pos-offsets[i-d]))
        case repGTrefDelta:
            base=m.take(algo.Size())
        default:return nil,false,repGTcorrupt("entry kind")
        }
        if m.err!=nil{return nil,false,m.err}
        if mode!=repGTModeZ{return nil,false,nil}
        size:=int64(m.uv(1<<40));nz:=int(m.uv(1<<20))
        if m.err!=nil{return nil,false,m.err}
        if nz==0||nz>len(pieces)-pi{return nil,false,repGTcorrupt("recipe pieces exhausted")}
        var scratch [48]byte
        eh:=append(repGTencodeEntryHeader(scratch[:0],kind,size),base...)
        if int64(len(eh))>end-pos{return nil,false,repGTcorrupt("header size")}
        offsets=append(offsets,pos);add(pos,int64(len(eh)),[32]byte{},eh);pos+=int64(len(eh))
        var total int64
        for _,pc:=range pieces[pi:pi+nz]{
            if pc.size<0||pc.size>64<<20-total||pc.size>end-pos{return nil,false,repGTcorrupt("compressed entry size")}
            add(pos,pc.size,pc.sha,nil);pos+=pc.size;total+=pc.size
        }
        pi+=nz
    }
    if m.err!=nil{return nil,false,m.err}
    if pi!=len(pieces)||m.pos!=len(m.b)||pos!=end{return nil,false,repGTcorrupt("complete pre-checksum geometry")}
    return spans,true,nil
}

func gitPhysicalReadRange(c *repCall,spans []gitPhysicalReadSpan,off,n int64,w io.Writer)error{
    for _,q:=range spans{
        lo,hi:=max(off,q.off),min(off+n,q.off+q.n)
        if lo>=hi{continue}
        b:=q.literal
        if b==nil{var err error;b,err=c.getExact(q.id,q.n);if err!=nil{return err}}
        if int64(len(b))!=q.n{return repGTcorrupt("exact span length")}
        part:=b[lo-q.off:hi-q.off]
        wrote,err:=w.Write(part);if err!=nil{return err};if wrote!=len(part){return io.ErrShortWrite}
    }
    return nil
}
'''
anchor='type gitDecoder struct{}'
assert base.count(anchor)==1
out=base.replace(anchor,helper+'\n'+anchor)
anchor='''case repKindSQLite:
		return func(w io.Writer) error { return sqliteReadRange(c, off, n, w) }, nil'''
assert out.count(anchor)==1
out=out.replace(anchor,'''case repKindGit:
        if n <= 64<<20 {
            spans,ok,err:=gitPhysicalRangePlan(c,off,n)
            if err!=nil{return nil,err}
            if ok{return func(w io.Writer)error{return gitPhysicalReadRange(c,spans,off,n,w)},nil}
        }
    '''+anchor)
(p/'working.go').write_text(out)
# Native tests share one implementation across both real format-specific fixtures.
# Preserve the separate reference sources as independent prior evidence.
src=original[:original.index('type gitPhysicalSpan2053 struct')]+original[end:]
src=src.replace('func TestBacklogActualGitPhysicalRange2053(t *testing.T) {','func TestBacklogNativeGitPhysicalRange2059(t *testing.T) {\n for _,format:=range []struct{id int;algo repGTAlgo;trailer int}{{2053,repGTSHA1,20},{2054,repGTSHA256,32}}{t.Run(fmt.Sprint(format.id),func(t *testing.T){')
src=src.replace('"/tmp/zs-resume/studies/2053/manifest.json"','fmt.Sprintf("/tmp/zs-resume/studies/%d/manifest.json",format.id)').replace('repGTSHA1, repGitLimits()', 'format.algo, repGitLimits()').replace('sha1Size2053','format.trailer')
src=src.replace('var noNative bool','var fullFetched, fullRecords int64')
old='''if i == 0 {
						native, e := repRangeReader(call, off, 4096)
						must(e)
						noNative = native == nil
					}
					var out bytes.Buffer
					must(gitRangeReference2053(call, off, 4096, &out))'''
assert src.count(old)==1
src=src.replace(old,'''native,e:=repRangeReader(call,off,4096);must(e)
                    if native==nil{t.Fatal("native direct range absent")}
                    var out bytes.Buffer
                    must(native(&out))
                    // Separately price representative complete stock reads
                    // against the same exact range; do not mix counters.
                    if i<4&&shape=="cold"{
                      stock:=s.newRepSource(builder.descs,nil)
                      env:=&repEnv{Src:stock,Limits:repProdLimits}
                      var whole bytes.Buffer
                      nn,ss,e:=env.reconstruct(id,&whole);must(e)
                      if nn!=int64(len(raw))||ss!=sha||!bytes.Equal(whole.Bytes()[off:off+4096],out.Bytes()){t.Fatal("stock full control")}
                      stock.close();fullFetched+=stock.stats.LogicalBytes;fullRecords+=stock.stats.Chunks
                    }''')
src=src.replace('native-direct-range-absent=%t requests=64 logical-output=%d fetched-decoded=%d records=%d", x.Mode, shape, noNative, 64*4096, fetched, records','requests=64 logical-output=%d fetched-decoded=%d records=%d stock-full-sample-bytes=%d stock-full-sample-records=%d",x.Mode,shape,64*4096,fetched,records,fullFetched,fullRecords')
old='''if e := gitRangeReference2053(c, int64(len(raw)-1), 1, io.Discard); e == nil {
				t.Fatal("checksum must not be reconstructed without full proof")
			}'''
assert src.count(old)==1
src=src.replace(old,'''for _,q:=range [][2]int64{{int64(len(raw)-1),1},{int64(len(raw)-format.trailer-1),2}}{
               native,e:=repRangeReader(c,q[0],q[1]);must(e)
               if native!=nil{t.Fatal("checksum must fall back to whole proof")}
            }
            var reconstructed bytes.Buffer
            nn,ss,e:=env.reconstruct(id,&reconstructed);must(e)
            if nn!=int64(len(raw))||ss!=sha||!bytes.Equal(reconstructed.Bytes(),raw){t.Fatal("exact trailer fallback proof")}
            // Exact shape corruption is detected before any output. We
            // mutate only this private local loaded descriptor, never CAS.
            originalSize:=c.Rep.Size;c.Rep.Size++
            native,e:=repRangeReader(c,0,12)
            if e==nil||native!=nil{t.Fatal("malformed complete physical geometry accepted")}
            c.Rep.Size=originalSize
            native,e=repRangeReader(c,0,12);must(e)
            if native==nil{t.Fatal("header range absent")}
            if e=native(shortGitWriter2059{});e!=io.ErrShortWrite{t.Fatal("short writer",e)}''')
src=src.replace('const format.trailer = 20','}) }\n}\n\ntype shortGitWriter2059 struct{}\nfunc(shortGitWriter2059)Write(p []byte)(int,error){return len(p)-1,nil}')
# remove old function trailing brace already closing original test: add closure before it
src=src.replace('\n}\n\n}) }\n}', '\n}) }\n}')
(p/'regression_test.go').write_text(src)
