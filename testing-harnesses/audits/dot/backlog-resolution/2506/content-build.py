import pathlib,hashlib,difflib,subprocess,tempfile,os
p=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-base235/zeros3.go');raw=base.read_bytes();assert hashlib.sha256(raw).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
with tempfile.TemporaryDirectory(dir=os.environ.get('TMPDIR','/tmp')) as d:
 t=pathlib.Path(d)/'zeros3.go';t.write_bytes(raw);subprocess.run(['patch','--fuzz=0',str(t),str(p/'native-narrow.patch')],check=True);s=t.read_text();old='cfEnd, cfLast int64             // physical data end and latest bounded cut hint';assert s.count(old)==1;s=s.replace(old,'cfEnd int64 // physical data end\n cfSeen bool // the header cut has been discovered')
 a=s.index('\t\t\t// Separate the small frame header',s.index('case pqCFrame:'));z=s.index('\n\t\t\tcontinue\n\t\tcase pqSeek:',a)
 s=s[:a]+'''\t\t\t// The producer may remove/reinsert a changed physical chunk, shifting
			// every subsequent ordinal. Sample stable encoded component content
			// instead of ordinal or accumulated size. Large components are cut
			// directly; smaller ones get a proportional deterministic chance
			// against twice the CDC minimum, leaving room under limit's budget.
			const target = 2 * cdcMinChunkSize
			prefix := min(n, int64(64))
			if int64(len(hdr)) < prefix {
				if !eof { wait(); return }
				w.state = pqDone
				return
			}
			if !w.cfSeen {
				w.places = append(w.places, pqCut{w.next, 1})
				w.cfSeen = true
			} else {
				selected := n >= target
				if !selected && n >= cdcFormatMinSegment {
					h := sha256.Sum256(hdr[:prefix])
					selected = int64(binary.LittleEndian.Uint32(h[:4])%target) < n
				}
				if selected { w.places = append(w.places, pqCut{w.next, cdcFormatMinSegment}) }
			}
			w.next += n
			if w.next == w.cfEnd {
				w.places = append(w.places, pqCut{w.next, cdcFormatMinSegment})
				w.state = pqDone
				return
			}'''+s[z:];t.write_text(s);subprocess.run(['gofmt','-w',str(t)],check=True);patch=''.join(difflib.unified_diff(raw.decode().splitlines(True),t.read_text().splitlines(True),'a/zeros3.go','b/zeros3.go'));assert len(patch.splitlines())<220;(p/'native-content.patch').write_text(patch);(p/'native.patch').write_text(patch)
