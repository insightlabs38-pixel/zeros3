from pathlib import Path
import sys,subprocess
parent,out=sys.argv[1:3]
subprocess.run(['python','studies/5187/portable_smoke.py',parent,out],check=True)
p=Path(out);s=p.read_text();a=s.index(' key:=sha256.Sum256');s=s[:a]+''' for i,b:=range inv {for seed:=0;seed<5;seed++{key:=sha256.Sum256(binary.BigEndian.AppendUint32([]byte("ZeroS3 reference session"),uint32(seed)));var w bytes.Buffer;if e:=WriteRecordsInventorySketch(&w,b,key,1024);e!=nil{panic(e)};fmt.Printf("%d %d %x %d\\n",i,seed,sha256.Sum256(w.Bytes()),w.Len())}}
}
''';p.write_text(s)
