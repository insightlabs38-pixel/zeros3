"""Emit individually attributable native variants from the frozen DF43 overlay."""
from pathlib import Path
import re,sys
src,lab,out = map(Path,sys.argv[1:4])
mode=sys.argv[4]
names=set(mode.split("+"))
known={"prefix","extent","dense","adaptive","map32","hybrid","guard","tail","rva"}
if names-known or "prefix" in names and "extent" in names or len(names&{"dense","map32","adaptive","hybrid"})>1 or len(names&{"guard","tail"})>1:
    raise ValueError(f"invalid variant {mode}")
base=src.read_text()
def one(a,b):
    global base
    assert base.count(a)==1,(mode,a,base.count(a))
    base=base.replace(a,b)
def change(dst,p,name):
    global base
    inp=p.read_text()
    a=re.search(r"^func "+name+r"\(",inp,re.M)
    b=re.search(r"^}\n",inp[a.start():],re.M)
    target=re.search(r"^func "+dst+r"\(",base,re.M)
    end=re.search(r"^}\n",base[target.start():],re.M)
    old=base[target.start():target.start()+end.end()]
    new=inp[a.start():a.start()+b.end()].replace("func "+name+"(", "func "+dst+"(",1)
    one(old,new)
if "prefix" in names:
    one("func repCLcompactILSlotsAt(d *repCLclrSource, bodies []repCLBodyInfo, dst []repCLSlot) ([]repCLSlot, error) {",
        """func repCLcompactILSlotsAt(d *repCLclrSource, bodies []repCLBodyInfo, dst []repCLSlot) ([]repCLSlot, error) {
    out, err := repCLappendCompactILSlotsAt(d, bodies, dst)
    if err != nil {return nil,err}
    repCLsortSlots(out)
    return out,nil
}

func repCLappendCompactILSlotsAt(d *repCLclrSource, bodies []repCLBodyInfo, dst []repCLSlot) ([]repCLSlot, error) {""")
    start=base.index("func repCLappendCompactILSlotsAt(")
    end=base.index("\n}\n",start)
    old=base[start:end]
    assert old.count("\n\trepCLsortSlots(out)")==1
    one(old,old.replace("\n\trepCLsortSlots(out)",""))
    one("\tall = repCLcompactBlobSlotsAt(f, data, c.blob, c.Blobs, c.Marks, all)",
        "\t// Only the table producer emits #Strings references. Keep that ordered prefix\n"+
        "\t// while appending signature and IL slots, then sort once below before emission.\n"+
        "\ttableSlots := len(all)\n\tall = repCLcompactBlobSlotsAt(f, data, c.blob, c.Blobs, c.Marks, all)")
    one("\tall, err = repCLcompactILSlotsAt(data, bodies, all)","\tall, err = repCLappendCompactILSlotsAt(data, bodies, all)")
    one("repCLstrExtra(c, all)","repCLstrExtra(c, all[:tableSlots])")
if "extent" in names:
    one("\tall = repCLcompactBlobSlotsAt(f, data, c.blob, c.Blobs, c.Marks, all)",
        "\ttableSlots := len(all)\n\tvar loTable, hiTable int64\n\tif tableSlots>0 {loTable,hiTable=all[0].Off,all[tableSlots-1].Off}\n\tall = repCLcompactBlobSlotsAt(f, data, c.blob, c.Blobs, c.Marks, all)")
    one("\textra, err := repCLstrExtra(c, all)", """\tleft, right := 0, 0
    if tableSlots > 0 {
      left = sort.Search(len(all), func(i int)bool{return all[i].Off>=loTable})
      right = left + sort.Search(len(all)-left,func(i int)bool{return all[left+i].Off>hiTable})
    }
    extra, err := repCLstrExtra(c, all[left:right])""")
if "dense" in names or "hybrid" in names:
    if "dense" in names:change("repCLstrExtra",lab/"control119_test.go","dense119")
    else:change("repCLstrExtra",lab/"adaptive119_test.go","hybrid119")
    a=re.search(r"^func map119\(",(lab/"control119_test.go").read_text(),re.M).start()
    src1=(lab/"control119_test.go").read_text()[a:]
    b=re.search(r"^}\n",src1,re.M).end()
    pos=base.index("func repCLstrExtra(")
    base=base[:pos]+src1[:b].replace("map119","repCLstrExtraSparse")+"\n"+base[pos:]
    one("return map119(c, q)","return repCLstrExtraSparse(c, q)")
if "adaptive" in names:
    change("repCLstrExtra",lab/"adaptive119_test.go","adaptive119")
if "map32" in names:change("repCLstrExtra",lab/"control119_test.go","map119")
if "guard" in names:change("repCLcheckSlots",lab/"control119_test.go","checkGuard119")
if "tail" in names:change("repCLcheckSlots",lab/"control119_test.go","checkTail119")
if "rva" in names:change("repCLoffToRVA",lab/"rva119_test.go","rvaDiff119")
out.write_text(base)
