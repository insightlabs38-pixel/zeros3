from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("4184","4198")
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put('[]int{512, 65536}', '[]int{512,16383,16384,65536}')
put('want /= 2','want = (want+1)/2')
put('want := n','''expectedFast:=n>=16384&&coverage=="all"
                if ma4198LargeLiveRaw(u)!=expectedFast{t.Fatal("unexpected gate",n,coverage,u)}
                want:=n''')
put('f := r.savingOf','f := r.ma4198IncumbentSaving')
put('f = r.ma4170SavingOf','f = r.savingOf')
s+='''
func TestMA4198RepackControls(t *testing.T){
    t.Run("default",TestDF72DefaultPassCompressesRawPacks)
    t.Run("selective",TestDF72RepackRawMinBenefit)
    t.Run("quiet",TestDF72QuietSegmentRotation)
    t.Log("MA4198 exact: established default and maintenance repack controls")
}
'''
b.write_text(s)
