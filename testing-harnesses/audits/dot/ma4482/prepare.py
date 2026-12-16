from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('"bytes"','"bytes"\n "crypto/sha256"')
s=s.replace('TestMA4470BloomFrameChoices','TestMA4482MultiGap')
s=s.replace('\n\tdefer func() { ma4470GapMode = 0 }()','').replace('[]int{0, 1, 2}','[]int{0}').replace('\n\t\t\t\tma4470GapMode = mode','')
s=s.replace('[]string{"wide-dispersed.parquet", "wide-clustered.parquet"}','[]string{"multigap.parquet"}')
s=s.replace('if len(filters) < 24 {','''spans,e:=f.Spans();ok4470(t,e)
        gaps:=0
        for _,s:=range spans{if s.Kind==repPQSpanGap && s.Len>64<<10 && s.Len<=2<<20{gaps++}}
        if gaps!=3{t.Fatal("real multi-gap fixture expected 3 eligible gaps",gaps)}
        if len(filters) != 40 {''')
s=s.replace('t.Logf("MA4470 case=%s mode=%d requests=%d components=%d recipe=%d full_source=%d tiny_source=%d source_calls=%d", key, mode, num, len(rt.Descs), len(recipe), fullBytes, tinyBytes, calls)',
'''t.Logf("MA4482 case=%s requests=%d components=%d recipe_bytes=%d recipe_sha=%x full_source=%d tiny_source=%d source_calls=%d", key, num, len(rt.Descs), len(recipe), sha256.Sum256(recipe), fullBytes, tinyBytes, calls)''')
assert 'ma4470GapMode' not in s
assert 'MA4482 case' in s
Path(sys.argv[2]).write_text(s)
