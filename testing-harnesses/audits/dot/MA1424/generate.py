from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='type rawSampler struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n blockLog uint8')
a='return &rawSampler{st: st, live: live, comp: newBlockCompressor(true, blockLog)}'
assert s.count(a)==1
s=s.replace(a,'return &rawSampler{st: st, live: live, blockLog: blockLog}')
a='if out, codec := r.comp.encode(data); codec != packCodecRaw && len(data) > 0 {'
assert s.count(a)==1
s=s.replace(a,'''// Memo hits, exhausted budgets and failed reads need no compressor.
            if r.comp == nil {
                r.comp = newBlockCompressor(true, r.blockLog)
            }
            '''+a)
(p/'src/zeros3.go').write_text(s)
