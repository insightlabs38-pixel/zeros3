import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;base=pathlib.Path(sys.argv[1]);old=base.read_text();s=old
a='type pqMeta struct {\n\tsize   int64';assert s.count(a)==1;s=s.replace(a,'type pqMeta struct {\n\tfooterOff int64\n\tsize   int64')
a='m := &pqMeta{size: size, meta: r.fields(0), have: map[string]pqTop{}}';assert s.count(a)==1;s=s.replace(a,'m := &pqMeta{size: size, footerOff:size-8-int64(len(raw)), meta: r.fields(0), have: map[string]pqTop{}}')
a='''\t\t\tn, sized := tcGet[int64](x.f, x.len)
\t\t\tif !ok || !sized || n <= 0 { // an old Bloom filter without its length is left out'''
b='''\t\t\tn, sized := tcGet[int64](x.f, x.len)
            if ok && !sized && x.off == 14 {
                var e error
                n, e = pqProjectLegacyBloomLength(read, off, m.footerOff)
                if e != nil { return nil, 0, e }
                if n > 0 { x.f.set(x.len,tcI32,n); sized=true }
            }
\t\t\tif !ok || !sized || n <= 0 { // unsupported legacy Bloom filters retain the prior optional-index omission'''
assert s.count(a)==1;s=s.replace(a,b)
# Footer boundary applied only to side extents; body/page logic unchanged.
a='''\t\t\tif off < 4 || n > size-8 || off > size-8-n {
\t\t\t\treturn damaged()
\t\t\t}
\t\t\trun, lo, hi'''
b='''\t\t\tif off < 4 || off > m.footerOff || n > m.footerOff-off {
\t\t\t\treturn damaged()
\t\t\t}
\t\t\trun, lo, hi'''
assert s.count(a)==1;s=s.replace(a,b)
h=pathlib.Path('studies/3256/header.go.txt').read_text().replace('parquetBloomHeader','pqProjectLegacyBloomHeader')
helper='''
// pqProjectLegacyBloomLength recovers the optional omitted length of a known
// unencrypted split-block filter. It reads only a bounded header, not the bitset.
func pqProjectLegacyBloomLength(read func(off,n int64)([]byte,error),off,footer int64)(int64,error){
 if off<4||off>=footer{return 0,errPQDamaged}
 want:=min(int64(128),footer-off)
 b,e:=read(off,want);if e!=nil{return 0,e};if int64(len(b))!=want{return 0,io.ErrUnexpectedEOF}
 n,h,e:=pqProjectLegacyBloomHeader(b);if e!=nil{return 0,nil}
 total:=n+int64(h)
 if total>footer-off||total>math.MaxInt32{return 0,errPQDamaged}
 return total,nil
}
'''
s+='\n'+h+'\n'+helper
# gofmt candidate in isolated generated file; diff base and final.
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'
s=subprocess.check_output([gofmt],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
