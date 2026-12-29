import pathlib,sys,subprocess,difflib,re
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
def sub(s,pattern,replacement):
 s,n=re.subn(pattern,lambda m:replacement,s,count=1);assert n==1,pattern;return s
s=sub(old,r'(type EROFSView struct \{)', 'type EROFSView struct {\n devices []erofsDevice\n extraOwners []*VolumeReader')
s=sub(s,r'func OpenEROFS\(r io.ReaderAt, size, offset, length int64\) \(\*EROFSView, error\) \{','func OpenEROFS(r io.ReaderAt,size,offset,length int64)(*EROFSView,error){return OpenEROFSDevices(r,size,offset,length,nil)}\nfunc OpenEROFSDevices(r io.ReaderAt,size,offset,length int64,sources []EROFSDeviceSource)(*EROFSView,error){')
s=sub(s,r'v.incompat&\^uint32\(4\) != 0','v.incompat&^uint32(12) != 0')
s=sub(s,r'\bn, e := v.Node\(v.root\)','if e:=v.bindDevices(b,sources);e!=nil{return nil,e}\n n,e:=v.Node(v.root)')
s=sub(s,r'layout == 4 && v.incompat&4 == 0','layout == 4 && v.incompat&12 == 0')
start=s.index('func (v *EROFSView) Close()');end=s.index('\nfunc (v *EROFSView) RootNID()',start)
s=s[:start]+'func(v *EROFSView) Close()error{var err error;if v.owner!=nil{err=v.owner.Close()};for _,x:=range v.extraOwners{err=errors.Join(err,x.Close())};return err}\n'+s[end:]
start=s.index('func (v *EROFSView) mapRange(');end=s.index('\nfunc (v *EROFSView) readNodeAt(',start)
s=s[:start]+'''func(v *EROFSView)mapRange(n EROFSNode,off,length int64,fn func(logical,physical,length int64,zero bool)error)error{return v.mapDeviceRange(n,off,length,func(device uint16,logical,physical,length int64,zero bool)error{if device!=0{return erofsBad("extra device requires explicit mapped source")};return fn(logical,physical,length,zero)})}
'''+s[end:]
s=sub(s,r'v.mapRange\(n, off, length, func\(at, physical, k int64, zero bool\) error \{','v.mapDeviceRange(n,off,length,func(device uint16,at,physical,k int64,zero bool)error{')
# Only the read inside readNodeAt should route to the selected source.
i=s.index('func (v *EROFSView) readNodeAt(');j=s.index('\nfunc (v *EROFSView) ReadInodeAt(',i);subpart=s[i:j];assert subpart.count('v.read(b, physical)')==1;s=s[:i]+subpart.replace('v.read(b, physical)','v.readDevice(device,b,physical)')+s[j:]
s+='\n'+p.joinpath('devices.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
