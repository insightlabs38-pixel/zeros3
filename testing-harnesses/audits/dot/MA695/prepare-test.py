from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA694','MA695')
s=s.replace('loose := os.Getenv("MA695_PACK") != "packed"','mode:=os.Getenv("MA695_PACK")\n loose:=mode=="loose"\n skip:=func(n string)bool {return mode=="R" && n[0]==\'R\' || mode=="RE" && (n[0]==\'R\' || n[0]==\'E\')}')
s=s.replace('newTestPlanPack693(t, cacheRoot, "migrated")','newTestPlanPack693(t, cacheRoot, "migrated",skip)')
s=s.replace('close, bytes, _ :=','close, bytes, mutableBytes :=')
s=s.replace('var packed int64','var packed,mutable int64')
s=s.replace('packed = bytes','packed = bytes\n mutable=mutableBytes')
s=s.replace("active[k] = true","if !skip(k) {active[k] = true}")
s=s.replace('beforeKeys {\n\t\t\tif !skip','beforeKeys {\n\t\t\tif !skip')
s=s.replace('packed_bytes=%d removals=','packed_bytes=%d mutable_before=%d removals=').replace('packed, moves, superseded','packed, mutable, moves, superseded')
s=s.replace('if !loose && (len(moves) != 2 || moves[1] != 0)', '''if mode=="RE" && len(superseded)!=0 {t.Fatalf("unexpected same-key replacement outside mutable memo kinds: %v",superseded)}
 if mode=="R" {for _,k:=range superseded {if k[0]=='R' {t.Fatal("R was packed")}}}
 if !loose && (len(moves) != 2 || moves[1] != 0)''')
s=s.replace('src string, mode string)', 'src string, mode string,skip func(string)bool)')
s=s.replace('if ent.IsDir() || len(n) != 65 {','if ent.IsDir() || len(n) != 65 || skip(n) {')
Path(argv[2]).write_text(s)
