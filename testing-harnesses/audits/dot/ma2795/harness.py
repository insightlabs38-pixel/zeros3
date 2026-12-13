from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text().replace("TestMA2777NativeLocatorProbes","TestMA2795NativeSpanReuse").replace("MA2777 shape=","MA2795 shape=")
a=s.index("	var authentic")
s=s[:a]+'''	stocks,reused:=ma2795StockSpans.Load(),ma2795ReusedSpans.Load()
'''+s[a:]
b=s.rindex("\n}")
s=s[:b]+'''
	t.Logf("MA2795 trace=%t mode=%s repeated=%d reused=%d",ma2795Trace,os.Getenv("MA2795_SPAN"),ma2795StockSpans.Load()-stocks,ma2795ReusedSpans.Load()-reused)
'''+s[b:]
Path(dst).write_text(s)
