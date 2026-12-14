from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func ma3236Data(");j=s.index("func TestMA3236CompleteStats",i)
cli='''
func TestMA3242CLISeed(t *testing.T){
 dir:=os.Getenv("MA3242_FIXTURE")
 if dir==""{t.Skip("CLI fixture path not assigned")}
 if _,e:=os.Stat(dir);!os.IsNotExist(e){t.Fatal("refusing to reuse unknown seed directory",e)}
 s:=b3Store(t,dir,true)
 ma3236Data(t,s,270)
 mustOK(t,s.nsConsolidate(true))
 mustOK(t,s.Close())
 t.Log("MA3242 persisted CLI comparison fixture")
}
'''
fresh=s[s.index("func TestMA3236LateNamespaceDamage"):s.index("var ma3236Sink")]
fresh=fresh.replace("MA3236","MA3242").replace("\tdefer ma3236Fast.Store(false)\n","")
fresh=fresh.replace("for _, fast := range []bool{false, true} {","for range 1 {")
fresh=fresh.replace("\t\tma3236Fast.Store(fast)\n","")
fresh=fresh.replace('"partial Stats after namespace damage fast=%v err=%v", fast, e','"partial Stats after namespace damage err=%v", e')
assert "ma3236Fast" not in fresh and "fast=" not in fresh
b.write_text('package main\nimport ("errors";"fmt";"os";"path/filepath";"reflect";"testing")\n'+s[i:j]+cli+fresh)
