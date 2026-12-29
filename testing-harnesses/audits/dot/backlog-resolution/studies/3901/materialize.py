from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();s=old
marker='  read -offset N -length N [-gen N] VOLUME             bytes to stdout'
assert s.count(marker)==1
s=s.replace(marker,marker+'''
  proof -gen N -range OFF:LEN -max-wire N -max-output N VOLUME
                                                       local proof bytes to stdout, exact root receipt to stderr
  proof-verify -gen N -commit SHA -range OFF:LEN -max-wire N -max-output N [-proof FILE|-] VOLUME
                                                       independently verify with a trusted root and ordered scope;
                                                       selected bytes to stdout, no store needed''')
m='\tcmd := args[0]\n\tf := flag.NewFlagSet("volume "+cmd, flag.ExitOnError)'
assert s.count(m)==1
s=s.replace(m,'\tcmd := args[0]\n if cmd=="proof"||cmd=="proof-verify"{volFail(runVolumeProofCLI(cmd,args[1:]));return}\n\tf := flag.NewFlagSet("volume "+cmd, flag.ExitOnError)')
code='''// The proof CLI is intentionally local-only. The independent verifier never
// derives root trust from its input envelope or opens a store.
type volumeProofFlags []VolumeProofRange
func(a *volumeProofFlags)String()string{return fmt.Sprint([]VolumeProofRange(*a))}
func(a *volumeProofFlags)Set(s string)error{
 off,len0,ok:=strings.Cut(s,":");if !ok{return fmt.Errorf("want OFF:LEN")}
 var x,y volSizeFlag
 if e:=x.Set(off);e!=nil{return e};if e:=y.Set(len0);e!=nil{return e}
 *a=append(*a,VolumeProofRange{int64(x),int64(y)});return nil
}

func runVolumeProofCLI(cmd string,args []string)error{
 f:=flag.NewFlagSet("volume "+cmd,flag.ContinueOnError)
 f.Usage=func(){fmt.Fprintln(f.Output(),volUsage)}
 var q volumeProofFlags;f.Var(&q,"range","ordered byte range OFF:LEN; repeat as needed")
 var maxWire,maxOutput volSizeFlag
 f.Var(&maxWire,"max-wire","maximum complete proof bytes")
 f.Var(&maxOutput,"max-output","maximum total requested bytes")
 gen:=f.Uint64("gen",0,"explicit immutable generation")
 var dir,commit,proof *string
 if cmd=="proof"{dir=f.String("store","./zeros3-data","offline store")}else{
  commit=f.String("commit","","independently trusted exact root SHA-256")
  proof=f.String("proof","-","proof file or - for stdin")
 }
 if e:=f.Parse(args);e!=nil{return e}
 seen:=map[string]bool{};f.Visit(func(x *flag.Flag){seen[x.Name]=true})
 if f.NArg()!=1||*gen==0||!seen["max-wire"]||!seen["max-output"]||!validSnapshotUUID(f.Arg(0))||int64(maxWire)>=int64(math.MaxInt){return fmt.Errorf("volume proof: explicit volume, generation and wire/output budgets required")}
 vol:=f.Arg(0)
 if _,e:=volumeProofRequest(q,int64(maxWire),int64(maxOutput));e!=nil{return e}
 if cmd=="proof"{
  if _,e:=os.Stat(filepath.Join(*dir,"FORMAT.json"));e!=nil{return e}
  lock,e:=acquireStoreLock(*dir,false);if e!=nil{return e};defer lock.release()
  s,e:=OpenStoreShared(*dir);if e!=nil{return e};defer s.Close()
  root,e:=s.VolumeRootAt(vol,*gen);if e!=nil{return e}
  wire,e:=s.VolumeRangeProof(vol,*gen,q,int64(maxWire),int64(maxOutput));if e!=nil{return e}
  if _,e=io.Copy(os.Stdout,bytes.NewReader(wire));e!=nil{return e}
  return json.NewEncoder(os.Stderr).Encode(map[string]any{"volume":vol,"generation":root.Gen,"commitment":hex.EncodeToString(root.commit[:]),"wire_bytes":len(wire)})
 }
 b,e:=hex.DecodeString(*commit);if e!=nil||len(b)!=32{return fmt.Errorf("volume proof: independently trusted root commitment required")}
 trusted:=[32]byte(b)
 var in io.Reader=os.Stdin
 if *proof!="-"{file,e:=os.Open(*proof);if e!=nil{return e};defer file.Close();in=file}
 wire,e:=io.ReadAll(io.LimitReader(in,int64(maxWire)+1));if e!=nil{return e}
 if int64(len(wire))>int64(maxWire){return fmt.Errorf("volume proof: wire budget")}
 got,e:=VerifyVolumeRangeProof(vol,*gen,trusted,q,wire,int64(maxWire),int64(maxOutput));if e!=nil{return e}
 // Only verified ordered data reaches stdout. The range lengths and digests
 // are a separate stderr receipt; EOF may clip any requested length.
 type receipt struct{Offset int64 `json:"offset"`;Requested int64 `json:"requested"`;Bytes int `json:"bytes"`;SHA string `json:"sha256"`}
 rows:=make([]receipt,0,len(q))
 for i,v:=range got{if _,e=io.Copy(os.Stdout,bytes.NewReader(v));e!=nil{return e};sum:=sha256.Sum256(v);rows=append(rows,receipt{q[i].Off,q[i].Len,len(v),hex.EncodeToString(sum[:])})}
 return json.NewEncoder(os.Stderr).Encode(map[string]any{"volume":vol,"generation":*gen,"commitment":*commit,"ranges":rows})
}

'''
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+code).encode()).decode().split('package main\n',1)[1]
marker='func runVolume(args []string) {'
assert s.count(marker)==1
s=s.replace(marker,part+marker)
# gofmt only changed runVolume prefix to preserve owner source.
a=s.index('func runVolume(args []string)');b=s.index('// volumeHeads returns',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
s=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
