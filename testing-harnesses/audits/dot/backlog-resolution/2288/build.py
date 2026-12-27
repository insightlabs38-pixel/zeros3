from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a))
 s=s.replace(a,b)
once('''\tNoSeqModel bool
\t// CheckpointEvery''','''\tNoSeqModel bool
    // RecordReach records the immediate rank-decode proof's oldest source
    // position for each transformed compressed block.
    RecordReach bool
\t// CheckpointEvery''')
once('''\tUnitSizes []uint32 // bytes each unit contributed to the unit stream, in block order
\t// Checkpoints''','''\tUnitSizes []uint32 // bytes each unit contributed to the unit stream, in block order
    Reach []uint64 // optional compressed-block rank reach, in block order
\t// Checkpoints''')
once('''noModel: opt.NoSeqModel, ckEvery: opt.CheckpointEvery}''','''noModel: opt.NoSeqModel, recordReach: opt.RecordReach, ckEvery: opt.CheckpointEvery}''')
once('''res := &repZSResult{Skeleton: &p.skel, Stats: p.st, UnitSizes: p.usizes}''','''res := &repZSResult{Skeleton: &p.skel, Stats: p.st, UnitSizes: p.usizes, Reach: p.reach}''')
once('''\tnoModel bool
\tckEvery int''','''\tnoModel bool
    recordReach bool
    reach []uint64
\tckEvery int''')
once('''\t\tif u, ok := p.model.encode(v, trip); ok {
\t\t\trec.Model = true
\t\t\treturn u
\t\t}
\t}
\treturn repZSencodeTriples(trip)''','''        if p.recordReach { p.model.lo=math.MaxInt64 }
\t\tif u, ok := p.model.encode(v, trip); ok {
\t\t\trec.Model = true
            if p.recordReach {
                var reach uint64
                if p.model.lo != math.MaxInt64 && p.model.lo < v.start { reach=uint64(v.start-p.model.lo) }
                p.reach=append(p.reach,reach)
            }
\t\t\treturn u
\t\t}
\t}
    if p.recordReach { p.reach=append(p.reach,0) }
\treturn repZSencodeTriples(trip)''')
once('''repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: explicit})''','''repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: explicit, RecordReach:b.seek})''')
once('''\t\t// A reach table that cannot be built leaves the object on full-window restarts.
\t\tvar unitBytes int64
\t\tfor _, n := range result.UnitSizes {
\t\t\tunitBytes += int64(n)
\t\t}
\t\treach, rerr := zsBlockReach(result.Skeleton, bufio.NewReaderSize(io.NewSectionReader(units, 0, unitBytes), 1<<16),
\t\t\tbufio.NewReaderSize(io.NewSectionReader(plain, 0, sink.n), 1<<16))
\t\tif rerr == nil && len(reach) == len(sizes) {
\t\t\tout.Recipe = repReachAppend(out.Recipe, reach)
\t\t}''','''        // encode already round-trips each rank-coded record. Its optional
        // observation avoids replaying the private plaintext and unit files.
        // The unchanged full native representation proof independently
        // checks every admitted bound; absent/incomplete observations leave
        // ordinary full-window restarts.
        if len(result.Reach)==len(sizes) {out.Recipe=repReachAppend(out.Recipe,result.Reach)}''')
Path(sys.argv[2]).write_text(s)
