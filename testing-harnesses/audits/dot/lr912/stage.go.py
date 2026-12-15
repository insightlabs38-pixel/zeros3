from pathlib import Path
root=Path(__file__).resolve().parents[1]
s=(root/"lr907/cold_test.go").read_text().replace("TestLR907FreshSignedStore","TestLR912RotatedCDC").replace("LR907 exact","LR912 exact")
q='"ext4.raw","ext4.gz","squashfs.raw","squashfs.gz"'
assert s.count(q)==1
s=s.replace(q,q+',"sqlite-dense.raw","sqlite-sparse.raw","sqlite-sparse.gz"')
a=s.index("            rounds:=3")
b=s.index("                    t.Run(fmt.Sprintf",a)
s=s[:a]+'''            mode:=int64(0)
            if os.Getenv("LR912_DIRECT")=="1"{mode=4}
            for round:=range 1{
                for arm,mode:=range []int64{mode}{
'''+s[b:]
assert s.count("||pipe!=1{")==1
s=s.replace("if res.StatusCode!=http.StatusOK",'''wantPipe:=int64(1)
                        if name=="sqlite-sparse.gz" {
                            if int64(len(body))>=ingestAblate.pipeMin(){t.Fatal("below-threshold negative control unexpectedly grew",len(body))}
                            wantPipe=0
                        }
                        if res.StatusCode!=http.StatusOK''',1)
s=s.replace("||pipe!=1{","||pipe!=wantPipe||wantPipe==0&&gated!=0{",1)
for name in ("stock","direct"):
    (root/"lr912"/name/"audit_rotated_gate_test.go").write_text(s)
