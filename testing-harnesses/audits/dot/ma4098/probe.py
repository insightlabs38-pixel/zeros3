"""Derive longer, mixed-dtype kind-8 controls from the baseline harness."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("4058","4098").replace("LR964","MA4098")
def put(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
put("len(list) != 9","len(list) != 6")
put('[]string{"qwen", "smol", "olmo"}','[]string{"olmo","pythia","olmo-instruct"}')
put("var parts []int","""var parts []int
            word:=2
            expectedDtype:="BF16"
            const tensor=2<<20
            if family!="olmo-instruct"{word=4;expectedDtype="F32"}""")
put('s.Dtype != "BF16"','s.Dtype!=expectedDtype||len(part)!=tensor')
put('map[string]any{"dtype": "BF16", "shape": []int{len(part) / 2}, "data_offsets": []int{p, p + len(part)}}',
    'map[string]any{"dtype":expectedDtype,"shape":[]int{len(part)/word},"data_offsets":[]int{p,p+len(part)}}')
put("len(hdr) != 3","len(hdr) != 2")
put("[]int{16 << 10, 64 << 10, repModelWindow}","[]int{16<<10,32<<10,64<<10,128<<10,repModelWindow}")
put("recipe.Ops[0].W != 2 || recipe.Ops[0].E != width/2","recipe.Ops[0].W!=word||recipe.Ops[0].E!=width/word")
put("tensorCount != 3","tensorCount != 2")
put('dense := []query{{base + (128 << 10), 128 << 10}, {base + (512 << 10) - 2048, 384 << 10}, {base + (1 << 20), 192 << 10}}',
    '''dense:=[]query{{base+(512<<10),512<<10},{base+tensor-2048,1024<<10},{base+tensor+(256<<10),512<<10}}
        wide:=[]query{{base+((1<<20)-411),2<<20}}''')
put('((512<<10)-4096)','(tensor-4096)')
put('[]struct {\n\t\t\t\t\t\tname string\n\t\t\t\t\t\tqs   []query\n\t\t\t\t\t}{{"edges", edge}, {"scatter", scatter}, {"dense", dense}}',
    '[]struct{name string;qs []query}{{"edges",edge},{"scatter",scatter},{"dense",dense},{"wide",wide}}')
Path(sys.argv[2]).write_text(s)
