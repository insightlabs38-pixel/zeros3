from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
r=Path(sys.argv[2]).read_text()
start=r.index("                // Existing native ingestion cut callback")
end=r.index("                continue",start)+len("                continue")
direct=r[start:end]
a=s.index('            sourceKey:=fmt.Sprintf("scratch-%d",i)')
b=s.index('            must(s.DeleteObject("amr",sourceKey))',a)+len('            must(s.DeleteObject("amr",sourceKey))')
s=s[:a]+direct+s[b:]
s=s.replace("TestBacklogNativeAMRFieldCost2316","TestBacklogNativeAMRDirectField2355")
# Actual function name varies; force the unique test declaration name.
import re
s=re.sub(r"func TestBacklog\w+\(t \*testing.T\)", "func TestBacklogNativeAMRDirectField2355(t *testing.T)",s,count=1)
s=s.replace("LOCAL2316","LOCAL2355").replace("NativeAMRPhysicalRead","NativeAMRDirectField")
# repeat 0/1 full, 2 sparse. The expected range bytes continue to use independent receipt.
s=s.replace("for _,r:=range f.Ranges{\n                    response", "for k,r:=range f.Ranges{\n                    if repeat==2&&k%5!=0{continue}\n                    response")
# The direct snippet still has a continue (loop body end); no staged Compose.
s=s.replace("\t\"context\"\n","")
Path(sys.argv[3]).write_text(s)
