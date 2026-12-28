from pathlib import Path
import sys,difflib,subprocess
d=Path(__file__).parent;base=Path(sys.argv[1]).read_text()
vl=(d.parent/'2591/vl.go.part').read_text().replace('vlFrame2591','bloscVLFrame').replace('vlChunk2591','bloscVLChunk').replace('openVLFrame2591','openBloscVLFrame')
vl=vl.replace('h[25]!=0xd3','h[25]!=0xd3 && h[25]!=0x12').replace('idx,e:=b2OpenChunk(r,v.end,r.size-t);','if h[25]!=0xd3{return nil,fmt.Errorf("nonempty frame is not VL")}\n idx,e:=b2OpenChunk(r,v.end,r.size-t);')
mp=(d.parent/'2593/mp.go.part').read_text().replace('mpScan2593','batchMPScan').replace('batchMetaInfo2593','batchFrameMeta').replace('parseBatchMeta2593','parseBatchFrameMeta').replace('batchItem2593','batchRawItem')
part=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n'+vl+mp+(d/'api.go.part').read_text()).encode()).decode().split('\n',1)[1].lstrip()
s=base.replace('type B2NDInfo struct {',part+'\n\ntype B2NDInfo struct {',1)
old='func b2Meta(r *b2Source, h []byte, hlen int64) ([]byte, error) {'
assert old in s;s=s.replace(old,old+'\n\treturn b2Metalayer(r, h, hlen, "b2nd")\n}\n\nfunc b2Metalayer(r *b2Source, h []byte, hlen int64, target string) ([]byte, error) {',1)
i=s.index('func b2Metalayer');s=s[:i]+s[i:].replace('if name == "b2nd" {','if name == target {',1).replace('return nil, fmt.Errorf("B2ND metalayer geometry")','\n\t\tif target == "b2nd" {\n\t\t\treturn nil, fmt.Errorf("B2ND metalayer geometry")\n\t\t}\n\t\treturn nil, fmt.Errorf("BatchArray metalayer geometry")\n\t',1)
s=s.replace('  b2nd-show TREE PATH','  batch-show TREE PATH [CHUNK]           inspect a regular variable-block BatchArray (offline)\n  batch-block TREE PATH CHUNK BLOCK       extract exact raw serialized block bytes (offline)\n  batch-item TREE PATH CHUNK BLOCK ITEM   extract exact raw MessagePack item bytes (offline)\n  b2nd-show TREE PATH',1)
s=s.replace('"b2nd-show": {2, 2, false}','"batch-show": {2, 3, false}, "batch-block": {4, 4, false}, "batch-item": {5, 5, false},\n\t"b2nd-show": {2, 2, false}',1)
s=s.replace('cmd == "b2nd-read")','cmd == "b2nd-read" || cmd == "batch-show" || cmd == "batch-block" || cmd == "batch-item")',1).replace('B2ND commands use a local store','B2ND and BatchArray commands use a local store',1)
clause='''	case "batch-show":
		id, g := tg(arg[0])
		var st any
		var e error
		if len(arg) == 3 {
			k, err := strconv.Atoi(arg[2]); arrayFail(err)
			st, e = s.BatchFrameChunk(id, g, arg[1], k)
		} else { st, e = s.BatchFrameInspect(id, g, arg[1]) }
		arrayFail(e)
		b, e := json.MarshalIndent(st, "", "  "); arrayFail(e); fmt.Println(string(b))
	case "batch-block", "batch-item":
		id, g := tg(arg[0])
		k, e := strconv.Atoi(arg[2]); arrayFail(e)
		j, e := strconv.Atoi(arg[3]); arrayFail(e)
		var b []byte; var st BatchFrameReadStats
		if cmd == "batch-item" {
			i, err := strconv.Atoi(arg[4]); arrayFail(err)
			b, st, e = s.BatchItemRead(context.Background(), id, g, arg[1], k, j, i)
		} else { b, st, e = s.BatchBlockRead(context.Background(), id, g, arg[1], k, j) }
		arrayFail(e)
		if *out != "" { arrayFail(batchFileOutput(*out, b)); report, e := json.Marshal(st); arrayFail(e); fmt.Println(string(report)); return }
		_, e = os.Stdout.Write(b); arrayFail(e)
'''
temp='package main\nfunc f(cmd string){switch cmd {\n'+clause+'\n}}'
formatted=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=temp.encode()).decode()
start=formatted.index('\tcase "batch-show":');end=formatted.rindex('\n\t}')
formatted=formatted[start:end].lstrip('\n')+'\n'
s=s.replace('\tcase "b2nd-show":',formatted+'\tcase "b2nd-show":',1)
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
