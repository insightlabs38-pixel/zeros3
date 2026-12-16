from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4118","MA4148").replace("MA4148_DIR","MA4118_DIR").replace("ma4118Policy","ma4148Policy")
def put(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
put('"syscall"','"syscall"\n"sync/atomic"')
put('var ma4148Policy int','var ma4148Policy int\nvar ma4148Suppressed atomic.Int64')
put('for policy := range 4 {','for _,schedule:=range []string{"prune-before","prune-after"} {\n for policy := range 4 {')
put('t.Run(fmt.Sprint(policy), func(t *testing.T) {','t.Run(fmt.Sprintf("%s/%d",schedule,policy), func(t *testing.T) {')
put('''					if policy == 3 {
						ma4148Policy = 0
					}
''','')
put('''					three, one := empty, empty
					tc0, h0 := 0, 0
					if policy != 3 {
						for i := range 3 {
							l.put(fmt.Sprintf("stage-%d.safetensors", i), versions[i])
						}
						_, three, _ = ma4118Footprint(t, d)
						tc0, h0 = ma4118Depth(t, l, "stage-2.safetensors")
						ma4118Retire(t, l, 0, 1)
						l.exact("stage 2 with earlier base objects retired")
						_, one, _ = ma4118Footprint(t, d)
					}''',
'''                    for i:=range 3{l.put(fmt.Sprintf("stage-%d.safetensors",i),versions[i])}
                    _,three,_:=ma4118Footprint(t,d)
                    tc0,h0:=ma4118Depth(t,l,"stage-2.safetensors")
                    if schedule=="prune-before"{
                       ma4118Retire(t,l,0,1)
                       l.exact("stage 2 with earlier base objects retired")
                    }
                    _,one,_:=ma4118Footprint(t,d)''')
put('l.put(head, versions[3])',
    'ma4148Suppressed.Store(0)\n l.put(head, versions[3])\n suppressed:=ma4148Suppressed.Load()')
put('''					if policy == 3 {
						ma4118Retire(t, l)
					} else {
						ma4118Retire(t, l, 2)
					}''',
'''                    if schedule=="prune-before"{ma4118Retire(t,l,2)}else{ma4118Retire(t,l,0,1,2)}''')
put('MA4148 family=%s policy=%d three=%d',
    'MA4148 family=%s schedule=%s policy=%d suppressed=%d three=%d')
put('family, policy, three-empty, one-empty, two-empty, after-empty, tc0, h0, tc2, h2, source)',
    'family,schedule,policy,suppressed,three-empty,one-empty,two-empty,after-empty,tc0,h0,tc2,h2,source)')
put('''			t.Logf("MA4148 exact:''','''            }
			t.Logf("MA4148 exact:''')
b.write_text(s)
