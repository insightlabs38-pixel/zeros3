import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('if format == "vhd" || format == "vhdx" || format == "vhdx-zero" || format == "" {','if format=="vhd"||format=="vhdx"||format=="vhdx-zero"||format=="vmdk"||format==""{')
one('candidate = "vhdx"\n\t\t\t}', 'candidate="vhdx"\n }else if string(b[:4])=="KDMV"{candidate="vmdk"}')
one('d, e = imgVHDXParse(f, candidate == "vhdx-zero")\n\t\t}','d,e=imgVHDXParse(f,candidate=="vhdx-zero")\n }else if candidate=="vmdk"{d,e=imgVMDKParse(f)}')
s=s.replace('standalone VHD/VHDX','standalone VHD/VHDX/VMDK')
s=s.replace('raw|qcow2|vhd|vhdx|vhdx-zero]','raw|qcow2|vhd|vhdx|vhdx-zero|vmdk]')
s=s.replace('input raw/qcow2/vhd/vhdx/vhdx-zero; restore raw/qcow2','input raw/qcow2/vhd/vhdx/vhdx-zero/vmdk; restore raw/qcow2')
s=s.replace('input raw, qcow2, vhd, vhdx, vhdx-zero or auto by magic','input raw, qcow2, vhd, vhdx, vhdx-zero, vmdk or auto by magic')
s+='\n'+p.joinpath('vmdk.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
