from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index('func runNativeReplWindow(');j=s.index('// printNsReplicateSummary',i);f=s[i:j]
x='\t\tcredited := make(map[string]bool)'
assert f.count(x)==1
f=f.replace(x,x+'\n\t\tvar owners map[string]int\n\t\tif ma4358On.Load(){owners=make(map[string]int)}')
a=f.index('\t\t\tmine := make(map[string]bool)')
b=f.index('\n\t\t}',a)
old=f[a:b]
assert 'Stats.MissingChunkOccur++' in old
f=f[:a]+'''			if owners==nil {
				ma4358CreditLegacy(credited,missing,request.Chunks,&result.Stats)
			}else{
				ma4358CreditIndexed(owners,i+1,missing,request.Chunks,&result.Stats)
			}'''+f[b:]
legacy=('func ma4358CreditLegacy(credited,missing map[string]bool,chunks []syncChunkDescriptor,stats *syncStats) {\n'+
    '\n'.join(x[2:] if x.startswith('\t\t') else x for x in old.splitlines()).replace('request.Chunks','chunks').replace('result.Stats.','stats.')+'\n}\n')
f+=legacy+'''
func ma4358CreditIndexed(owners map[string]int, ord int, missing map[string]bool, chunks []syncChunkDescriptor, stats *syncStats){
	for _,chunk:=range chunks{
		stats.TotalChunks++
		if !missing[chunk.SHA256]{stats.ChunksReused++;continue}
		who:=owners[chunk.SHA256]
		if who==0{
			owners[chunk.SHA256]=ord
			stats.UniqueChunksUploaded++
			stats.UploadedBytes+=chunk.Length
		}
		if who==0||who==ord{stats.MissingChunkOccur++}else{stats.ChunksReused++}
	}
}

'''
q.write_text(s[:i]+f+s[j:])
