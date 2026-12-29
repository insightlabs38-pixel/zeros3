import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('type imgFile struct {','type imgFile struct {\n virtual *imgVirtualDisk')
sig='func (f *imgFile) parse(format string) error {'
one(sig,sig+'''
 if format=="vhd"||format=="vhdx"||format=="vhdx-zero"||format==""{
  candidate:=format
  if candidate==""&&f.size>=8{b,e:=imgVirtualRead(f,0,8);if e!=nil{return e};if string(b)=="vhdxfile"{candidate="vhdx"}}
  if candidate==""&&f.size>=512{b,e:=imgVirtualRead(f,f.size-512,8);if e!=nil{return e};if string(b)=="conectix"{candidate="vhd"}}
  var d *imgVirtualDisk;var e error
  if candidate=="vhd"{d,e=imgVHDParse(f)}else if candidate=="vhdx"||candidate=="vhdx-zero"{d,e=imgVHDXParse(f,candidate=="vhdx-zero")}
  if e!=nil{return e};if d!=nil{f.virtual=d;f.vsize=d.size;f.cl=16;return nil}
 }
''')
one('st.id = hex.EncodeToString(h.Sum(nil)[:16])','if f.virtual!=nil{if e:=st.virtualIdentity(h);e!=nil{return e}}\n st.id = hex.EncodeToString(h.Sum(nil)[:16])')
one('if !f.qcow {\n\t\tat := off','if f.virtual!=nil{return f.virtual.walk(f,off,end,fn)}\n if !f.qcow {\n\t\tat := off')
one('func (f *imgFile) format() string {','func (f *imgFile) format() string {\n if f.virtual!=nil{return f.virtual.format}')
one('if f.backFmt == "" && b.qcow {','if f.backFmt == "" && (b.qcow||b.virtual!=nil) {')
one('Format   string // of the file: "raw", "qcow2" or "" (by its magic)','Format   string // input raw, qcow2, vhd, vhdx, vhdx-zero or auto by magic')
# Only input flag/help; exact original restore and logical raw/qcow2 exports remain existing.
s=s.replace('Disk images (qcow2, raw) as generations','Disk images (qcow2, raw, standalone VHD/VHDX) as generations',1)
s=s.replace('capture [-volume ID] [-chain] [-original] [-verify] [-format raw|qcow2]', 'capture [-volume ID] [-chain] [-original] [-verify] [-format raw|qcow2|vhd|vhdx|vhdx-zero]',1)
s=s.replace('-original: keep the image files byte for byte as well.','-original: keep the image files byte for byte as well.\n                                                      vhdx-zero explicitly normalizes unspecified/unmapped guest blocks to zeros.',1)
s=s.replace('f.StringVar(&c.Format, "format", "", "raw or qcow2")','f.StringVar(&c.Format, "format", "", "input raw/qcow2/vhd/vhdx/vhdx-zero; restore raw/qcow2")',1)
s+='\n'+p.joinpath('vhd.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
