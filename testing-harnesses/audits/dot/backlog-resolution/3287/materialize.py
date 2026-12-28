import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;base=pathlib.Path(sys.argv[1]);old=base.read_text();s=old
a='type ParquetBloomColumnReceipt struct {';start=s.index(a);end=s.index('func parquetBloomExtent',start)
q=s[start:end]
a='BlocksRead                  int'
# match actual gofmt field line robustly
import re
q,n=re.subn(r'(\n\s*BlocksRead)\s+int',r'\1, BlockReads int',q,count=1);assert n==1
q,n=re.subn(r'(\n\s*WireRead)\s+int64',r'\1 int64\n ReadCalls int',q,count=1);assert n==1
q,n=re.subn(r'(\n\s*left)\s+int64',r'\1 int64\n calls int',q,count=1);assert n==1
a='r.left -= int64(len(p))';assert q.count(a)==1;q=q.replace(a,a+'\n r.calls++')
s=s[:start]+q+s[end:]
a='rd := &parquetBloomRead{ctx, in, l.MaxWireBytes}';assert s.count(a)==1;s=s.replace(a,'rd := &parquetBloomRead{ctx:ctx,in:in,left:l.MaxWireBytes}')
a=s.index('\t\tblocks := map[uint32][32]byte{}',s.index('func (s *Store) ProbeParquetProducerBloom'))
b=s.index('\n\t\treceipt.BlocksRead = len(blocks)',a)
s=s[:a]+'''        // Hash in caller order, then read each truly adjacent run of
        // requested blocks once. No gap bytes or additional membership
        // assumptions; per-read scratch is bounded to 1 MiB.
        blocks:=map[uint32][32]byte{}
        var ids []uint32
        receipt.Probes=make([]ParquetBloomProbe,0,len(request.Values))
        for _,v:=range request.Values{
            if e=ctx.Err();e!=nil{return fail(e)}
            h64:=repZSnewXXH64();h64.write(v);hv:=h64.sum()
            id:=uint32(((hv>>32)*uint64(n/32))>>32)
            if _,ok:=blocks[id];!ok{blocks[id]=[32]byte{};ids=append(ids,id)}
            receipt.Probes=append(receipt.Probes,ParquetBloomProbe{Hash:hv,Block:id})
        }
        slices.Sort(ids)
        var scratch []byte
        for i:=0;i<len(ids);{
            j:=i+1
            for j<len(ids)&&j-i<(1<<20)/32&&ids[j]==ids[j-1]+1{j++}
            size:=32*(j-i)
            if int64(size)>rd.left{return fail(fmt.Errorf("Parquet Bloom read budget"))}
            if cap(scratch)<size{scratch=make([]byte,size)}else{scratch=scratch[:size]}
            if e=repPQreadFull(rd,scratch,off+int64(h)+32*int64(ids[i]));e!=nil{return fail(e)}
            receipt.BlockReads++
            for k:=i;k<j;k++{var b [32]byte;copy(b[:],scratch[32*(k-i):]);blocks[ids[k]]=b}
            i=j
        }
        for i:=range receipt.Probes{
            r:=&receipt.Probes[i];b:=blocks[r.Block];may:=true
            for k,salt:=range salts {if binary.LittleEndian.Uint32(b[k*4:])&(uint32(1)<<((uint32(r.Hash)*salt)>>27))==0{may=false;break}}
            r.ProducerMayContain=may
        }
'''+s[b:]
a='out.WireRead = l.MaxWireBytes - rd.left';assert s.count(a)==1;s=s.replace(a,a+'\n out.ReadCalls=rd.calls')
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';s=subprocess.check_output([gofmt],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
