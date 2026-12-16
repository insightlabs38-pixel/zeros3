from pathlib import Path
import sys
p,t=map(Path,sys.argv[1:]);s=p.read_text()
s=s.replace(" && ma4470GapMode!=0","")
needle='var ma4470GapMode int\n\n'
assert s.count(needle)==1
s=s.replace(needle,"").replace("ma4470GapCuts","repPQBloomGapCuts")
i=s.index("\n    var cut []int64",s.index("func (e *repPQencoder) repPQBloomGapCuts"))
j=s.index("\n    if cut[len(cut)-1]",i)
s=s[:i]+'''
    var bloomBytes int64
    for _,r:=range compact{bloomBytes+=r[1]-r[0]}
    if bloomBytes<s.Len*3/4{return nil}
    cut:=[]int64{0}
    for _,r:=range compact{
        if r[0]>cut[len(cut)-1]{cut=append(cut,r[0])}
        cut=append(cut,r[1])
    }'''+s[j:]
s=s.replace("if cuts:=e.repPQBloomGapCuts(s);",'''// Use the existing independently authenticated frame-component
		// representation. Preserve offsets, framing bytes and decode format.
		if cuts:=e.repPQBloomGapCuts(s);''')
assert "ma4470" not in s
p.write_text(s)
x=t.read_text().replace("TestMA4470BloomFrameChoices","TestMA4472CleanBloomFrameSplit").replace("MA4470 case=","MA4472 case=")
x=x.replace("\n\tdefer func() { ma4470GapMode = 0 }()","").replace("[]int{0, 1, 2}","[]int{1}").replace("\n\t\t\t\tma4470GapMode = mode","").replace("\n\t\t\tma4470GapMode = mode","")
assert "ma4470GapMode" not in x
a='recipe, e := repSCparquetRecipe(call)'
assert x.count(a)==1
x=x.replace(a,a+'''
            ok4470(t,e)
            parsed,e:=repSCparquetParsed(call);ok4470(t,e)
            frames:=0
            for _,q:=range parsed.Segs{if q.Kind==repPQSegFrameComp{frames++}}
            if frames<40{t.Fatal("large Bloom member split not used",frames)}
''')
a='t.Logf("MA4472 case=%s mode=%d requests=%d components=%d recipe=%d full_source=%d tiny_source=%d source_calls=%d", key, mode, num, len(rt.Descs), len(recipe), fullBytes, tinyBytes, calls)'
assert x.count(a)==1
x=x.replace(a,'''if tinyBytes>2_000_000||fullBytes>2_000_000{t.Fatal("wide metadata retained baseline demand",fullBytes,tinyBytes)}
            t.Logf("MA4472 case=%s mode=%d requests=%d frame_segments=%d recipe=%d full_source=%d tiny_source=%d source_calls=%d", key, mode, num, frames, len(recipe), fullBytes, tinyBytes, calls)''')
t.write_text(x)
