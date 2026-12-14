from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func diffObjects(");b=s.index("// printObjectDiff",a)
old=s[a:b]
i=old.index("{\n")
new=old[:i+2]+'''	if ma3018Cancel.Load(){return ma3018CancelableDiff(cfgA,cfgB)}
	return ma3018StockDiff(cfgA,cfgB)
}

var ma3018Cancel atomic.Bool

'''
new+=old.replace("func diffObjects(","func ma3018StockDiff(",1)
alt=old.replace("func diffObjects(","func ma3018CancelableDiff(",1)
alt=alt.replace("\tdone := make(chan struct{})","\tctx,cancel:=context.WithCancel(context.Background())\n\tdefer cancel()\n\tdone := make(chan struct{})",1)
alt=alt.replace("fetchSourceDescriptor(cfgB)","requestSyncDescriptorContext(ctx,cfgB,false,false,\"\")",1)
alt=alt.replace("\t<-done\n\tif errA", "\tif errA",1).replace("\tif errB != nil {","\t<-done\n\tif errB != nil {",1)
Path(sys.argv[2]).write_text(s[:a]+new+alt+s[b:])
