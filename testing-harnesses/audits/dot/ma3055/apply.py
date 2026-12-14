from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func TestDF92LooseInventoryConcurrentPublish(")
j=s.index("// Empty shard directories",i)
r=s[i:j]
def edit(x,y):
 global r
 assert r.count(x)==1,(x,r.count(x))
 r=r.replace(x,y)
edit("for i := 0; !stop.Load(); i++ {","""// Bound fixture work independently of scheduler relative speed.
			for i := 0; i < 48 && !stop.Load(); i++ {""")
edit("	ready := make(chan bool, 3)\n","""	ready := make(chan bool, 3)
	// Do not rely on a scheduling accident to overlap the mark and a PUT.
	var duringMark atomic.Bool
	witness := b4Body(910123, 2400)
	withTestHook(t,func(point string){
		if point!=hookMaintMarked || !duringMark.CompareAndSwap(false,true){return}
		_,err:=s.PutObject("b","published-during-mark",witness,"application/octet-stream",nil)
		mustOK(t,err)
	})
""")
edit("	stopAndWait()\n	for _, p := range passes() {","""	stopAndWait()
	_,got,err:=s.GetObject("b","published-during-mark")
	if !duringMark.Load() || err!=nil || string(got)!=string(witness) {
		t.Fatalf("mark-overlap publication did not survive: marked=%v err=%v",duringMark.Load(),err)
	}
	for _, p := range passes() {""")
b.write_text(s[:i]+r+s[j:])
