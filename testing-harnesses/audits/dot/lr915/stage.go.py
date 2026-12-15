from pathlib import Path
root=Path(__file__).resolve().parents[1]
s=(root/"lr912/direct/audit_rotated_gate_test.go").read_text()
s=s.replace("TestLR912RotatedCDC","TestLR915ThreadCDC").replace("LR912 exact","LR915 exact")
p=s.index("now := time.Now()")
s=s[:p]+'''baseCPU,baseBatches,baseInvalid:=lr915CPU.Load(),lr915Batches.Load(),lr915Invalid.Load()
                        '''+s[p:]
q="elapsed := time.Since(now).Nanoseconds()"
assert s.count(q)==1
s=s.replace(q,q+'''
                        splitCPU,splitBatches,splitInvalid:=lr915CPU.Load()-baseCPU,lr915Batches.Load()-baseBatches,lr915Invalid.Load()-baseInvalid
                        if splitInvalid!=0||splitBatches==0||splitCPU<=0{t.Fatal("splitter CPU measurement failed",splitCPU,splitBatches,splitInvalid)}
                        t.Logf("LR915 splitter name=%s cpu_ns=%d batches=%d",name,splitCPU,splitBatches)
''')
q='[]string{"ext4.raw", "ext4.gz", "squashfs.raw", "squashfs.gz", "sqlite-dense.raw", "sqlite-sparse.raw", "sqlite-sparse.gz"}'
assert s.count(q)==1
s=s.replace(q,'[]string{"ext4.raw","squashfs.raw","sqlite-sparse.raw","ext4.gz"}')
for n in ("stock","direct"):
    (root/"lr915"/n/"audit_thread_gate_test.go").write_text(s)
