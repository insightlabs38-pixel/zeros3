import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('if format == "vhd" || format == "vhdx" || format == "vhdx-zero" || format == "" {','if format=="vhd"||format=="vhdx"||format=="vhdx-zero"||format=="vdi"||format=="vdi-zero"||format==""{')
one('if candidate == "" && f.size >= 512 {','if candidate==""&&f.size>=72{b,e:=imgVirtualRead(f,64,8);if e!=nil{return e};if binary.LittleEndian.Uint32(b)==0xbeda107f&&binary.LittleEndian.Uint32(b[4:])==0x00010001{candidate="vdi"}}\n if candidate==""&&f.size>=512{')
one('d, e = imgVHDXParse(f, candidate == "vhdx-zero")\n\t\t}','d,e=imgVHDXParse(f,candidate=="vhdx-zero")\n }else if candidate=="vdi"||candidate=="vdi-zero"{d,e=imgVDIParse(f,candidate=="vdi-zero")}')
s=s.replace('standalone VHD/VHDX','standalone VHD/VHDX/VDI')
s=s.replace('raw|qcow2|vhd|vhdx|vhdx-zero]','raw|qcow2|vhd|vhdx|vhdx-zero|vdi|vdi-zero]')
s=s.replace('vhdx-zero explicitly normalizes unspecified/unmapped guest blocks to zeros.','vhdx-zero / vdi-zero explicitly normalize unspecified guest blocks to zeros.')
s=s.replace('input raw/qcow2/vhd/vhdx/vhdx-zero; restore raw/qcow2','input raw/qcow2/vhd/vhdx/vhdx-zero/vdi/vdi-zero; restore raw/qcow2')
s=s.replace('input raw, qcow2, vhd, vhdx, vhdx-zero or auto by magic','input raw, qcow2, vhd, vhdx, vhdx-zero, vdi, vdi-zero or auto by magic')
s+='\n'+p.joinpath('vdi.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
