from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();c=Path(__file__).with_name('candidate.txt').read_text()
a='// removeSealDebris removes staged files of a seal or fold that stopped before'
assert s.count(a)==1;s=s.replace(a,c+a)
a='case "seal":\n\t\tfs := flag.NewFlagSet("journal seal", flag.ExitOnError)'
assert s.count(a)==1;s=s.replace(a,'''	case "merge-segments":
        fs:=flag.NewFlagSet("journal merge-segments",flag.ExitOnError)
        root:=fs.String("store","./zeros3-data","path to an offline store")
        fs.Parse(args[1:])
        rep,err:=sealMergeStore(*root);if err!=nil{log.Fatalf("zeros3: journal merge-segments: %v",err)}
        b,_:=json.MarshalIndent(rep,"","  ");fmt.Println(string(b))
    '''+a)
s=s.replace('want inspect, cursor, seal, unseal or salvage','want inspect, cursor, seal, merge-segments, unseal or salvage')
p.write_text(s)
