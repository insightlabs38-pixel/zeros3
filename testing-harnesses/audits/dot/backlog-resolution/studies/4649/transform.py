import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a[:90]
 s=s.replace(a,b)
replace('r io.ReaderAt\n directory *BtrfsPhysicalDirectory\n inodes', 'r io.ReaderAt\n directory *BtrfsPhysicalDirectory\n rootID uint64\n inodes')
replace('type BtrfsDataReadReceipt struct {Inode, Offset, Bytes uint64;', 'type BtrfsDataReadReceipt struct {Root, Inode, Offset, Bytes uint64;')
replace('v:=&BtrfsDataView{r:r,directory:d,inodes:make(map[uint64]btrfsDataInode),sums:make(map[uint64][]byte)}','return openBtrfsDataRoot(r,d,5,maxSectors,nil)\n}\nfunc openBtrfsDataRoot(r io.ReaderAt,d *BtrfsPhysicalDirectory,rootID uint64,maxSectors int,shared map[uint64][]byte)(*BtrfsDataView,error){\n v:=&BtrfsDataView{r:r,directory:d,rootID:rootID,inodes:make(map[uint64]btrfsDataInode),sums:shared};if v.sums==nil{v.sums=make(map[uint64][]byte)}')
replace('for _,t:=range d.Trees{if t.Root.ObjectID==7{for _,x:=range t.Items{','if shared==nil{for _,t:=range d.Trees{if t.Root.ObjectID==7{for _,x:=range t.Items{')
replace('v.sums[at]=x.Data[j:j+width]}}}}','v.sums[at]=x.Data[j:j+width]}}}}}')
replace('for _,t:=range d.Trees{if t.Root.ObjectID!=5{continue};for _,x:=range t.Items{if x.Key.Type!=1','found:=false;for _,t:=range d.Trees{if t.Root.ObjectID!=rootID{continue};if found{return bad()};found=true;for _,x:=range t.Items{if x.Key.Type!=1')
replace('return v,nil\n}\nfunc btrfsDataZero','if !found{return bad()};return v,nil\n}\nfunc btrfsDataZero')
replace('if v==nil{return fail(fmt.Errorf("Btrfs data: nil view"))};ino','if v==nil{return fail(fmt.Errorf("Btrfs data: nil view"))};rec.Root=v.rootID;ino')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n';p.write_text(s)
