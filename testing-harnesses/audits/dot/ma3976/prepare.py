from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
c=b.with_suffix('.3976.in')
subprocess.run([sys.executable,'ma3964/prepare.py',str(a),str(c)],check=True)
s=c.read_text().replace('MA3964','MA3976').replace('ma3964','ma3976')
c.unlink()
s=s.replace('var ma3976Mode int','var ma3976Mode int\nvar ma3976BeforeCandidate func(*Store)')
s=s.replace('for fixture := range 2 {','for _,fixture := range []int{1}{')
s=s.replace('range []int64{16<<10,24<<10,32<<10,48<<10,1<<20}','range []int64{24<<10}')
s=s.replace('for arm:=range 3{','for _,arm:=range []int{0,2}{')
x='s.space.floor=testFloor'
assert s.count(x)==1
s=s.replace(x,'''stageRoom:=headroom
          if arm==2{stageRoom+=48<<10}
          s.space.floor=testFloor''')
s=s.replace('testFloor/4+headroom','testFloor/4+stageRoom')
x='rep, e := s.maintainOnline(context.Background(), opt)'
assert s.count(x)==1
s=s.replace(x,'''var held *spaceAdmission
          if arm==2{
            ma3976BeforeCandidate=func(st *Store){
               if held!=nil{t.Fatal("fixture acquired admission twice")}
               var e error
               held,e=st.space.admit(st.root,48<<10)
               mustOK(t,e)
               if held.left!=48<<10{t.Fatal("did not register pending admission")}
               t.Cleanup(held.release)
            }
          }
          '''+x+'''
          ma3976BeforeCandidate=nil
          if arm==2{
            if held==nil{t.Fatal("race-to-pressure window not exercised")}
            held.release()
          }''')
i=s.index('        if pair[0].n > 12')
s=s[:i]+'''        if pair[2].after!=pair[0].after||pair[2].blocks!=pair[0].blocks {t.Fatalf("late admitted bytes did not return to rechecked stock: %+v",pair)}
        t.Logf("MA3976 exact: real in-flight reservation after stock check, physical pack totals equal")
      }
    }
  }
}
'''
assert 'authReadFull' not in s
b.write_text(s)
