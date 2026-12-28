from pathlib import Path
import sys,difflib,subprocess
d=Path(__file__).parent;base=Path(sys.argv[1]).read_text()
parts=(d.parent/'2598/arrow.go.part').read_text()
for a,b in {'ipcFB2598':'batchArrowFB','ipcMessage2598':'batchArrowMessage','message2598':'readBatchArrowMessage','schemaIDs2598':'batchArrowSchemaIDs','arrowBlock2598':'batchArrowBlock','arrowSchemaMeta2598':'batchArrowSchemaMeta','mpScan2593':'batchMPScan'}.items():parts=parts.replace(a,b)
part=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n'+parts+(d/'api.go.part').read_text()).encode()).decode().split('\n',1)[1].lstrip()
s=base.replace('type B2NDInfo struct {',part+'\n\ntype B2NDInfo struct {',1)
i=s.index('type bloscVLFrame struct');j=s.index('type bloscVLChunk struct',i);v=s[i:j]
v=v.replace('sparse               bool','sparse               bool\n\tfixedPlain           int64',1)
assert 'fixedPlain' in v
v=v.replace('h[25] != 0xd3 && h[25] != 0x12','h[25] != 0xd3 && h[25] != 0x93 && h[25] != 0x12',1)
v=v.replace('h[38] != 0xd3 {','h[38] != 0xd3 || h[47] != 0xd2 || h[52] != 0xd2 || h[57] != 0xd2 {',1)
v=v.replace('if !sparse {\n\t\tv.end += int64(data)\n\t}','''if !sparse {
		v.end += int64(data)
	}
	if h[25] == 0x93 {
		v.fixedPlain = int64(binary.BigEndian.Uint32(h[58:]))
		if v.fixedPlain < 1 || v.fixedPlain > arrayMaxChunk || v.logical <= 0 {
			return nil, fmt.Errorf("fixed VL frame chunk geometry")
		}
	}''',1)
v=v.replace('if h[25] != 0xd3 {','if h[25] != 0xd3 && h[25] != 0x93 {',1)
v=v.replace('slices.Sort(physical)','''if v.fixedPlain > 0 && int64(len(v.offsets)) != 1+(v.logical-1)/v.fixedPlain {
		return nil, fmt.Errorf("fixed VL frame chunk count")
	}
	slices.Sort(physical)''',1)
s=s[:i]+v+s[j:]
i=s.index('func (v *bloscVLFrame) chunk(');j=s.index('func (c *bloscVLChunk) block(',i);v=s[i:j]
v=v.replace('table, e := r.at(at+32, 4*nb)','''if v.fixedPlain > 0 && int64(n) != min(v.fixedPlain, v.logical-int64(j)*v.fixedPlain) {
		return nil, fmt.Errorf("fixed VL logical chunk size")
	}
	table, e := r.at(at+32, 4*nb)''',1)
s=s[:i]+v+s[j:]
i=s.index('func batchFileOutput(');j=s.index('// Checked FlatBuffers envelope',i);v=s[i:j]
v=v.replace('func batchFileOutput(path string, b []byte) error {','''func batchFileOutput(path string, b []byte) error {
	return batchAtomicOutput(path, func(dst io.Writer) error {
		n, e := dst.Write(b)
		if e == nil && n != len(b) { e = io.ErrShortWrite }
		return e
	})
}

func batchAtomicOutput(path string, write func(io.Writer) error) error {''',1)
old='''n, e := f.Write(b)
	if e != nil {
		return e
	}
	if n != len(b) {
		return io.ErrShortWrite
	}'''
assert old in v;v=v.replace(old,'if e = write(f); e != nil {\n\t\treturn e\n\t}',1)
s=s[:i]+v+s[j:]
s=s.replace('  batch-item TREE PATH CHUNK BLOCK ITEM','  batch-arrow TREE PATH [FIRST END]     stream standard Arrow IPC for a chunk interval (offline)\n  batch-item TREE PATH CHUNK BLOCK ITEM',1)
s=s.replace('"batch-show": {2, 3, false}','"batch-arrow": {2, 4, false}, "batch-show": {2, 3, false}',1)
s=s.replace('cmd == "batch-item")','cmd == "batch-item" || cmd == "batch-arrow")',1)
s=s.replace('\tcase "batch-show":','''	case "batch-arrow":
		id, g := tg(arg[0])
		first, end := 0, -1
		if len(arg) == 4 {
			var e error
			first, e = strconv.Atoi(arg[2]); arrayFail(e)
			end, e = strconv.Atoi(arg[3]); arrayFail(e)
		} else if len(arg) != 2 { usage() }
		if *out != "" {
			st, e := s.batchArrowFile(context.Background(), id, g, arg[1], first, end, *out)
			arrayFail(e)
			b, e := json.Marshal(st); arrayFail(e); fmt.Println(string(b))
		} else {
			_, e := s.BatchArrowReadTo(context.Background(), id, g, arg[1], first, end, os.Stdout)
			arrayFail(e)
		}
	case "batch-show":''',1)
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
