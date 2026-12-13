from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
one('type dirSyncResult struct {','type dirSyncResult struct {\n\tPlainFallbacks int')
start=s.index('func syncDirectory(')
end=s.index('// dirSyncJob',start)
m=s[start:end]
old='''		result.Synced++
		result.Stats.LogicalBytes += stats.LogicalBytes'''
assert m.count(old)==1
s=s[:start]+m.replace(old,'''		result.Synced++
		if stats.FellBackToPlainPut {
			result.PlainFallbacks++
		}
		result.Stats.LogicalBytes += stats.LogicalBytes''')+s[end:]
one('''	fmt.Fprintf(w, "Files failed:      %d\\n", r.Failed)
	fmt.Fprintln(w)
	printSyncStats(w, r.Stats)''','''	fmt.Fprintf(w, "Files failed:      %d\\n", r.Failed)
	if r.PlainFallbacks != 0 {
		fmt.Fprintf(w, "Files synced using ordinary PutObject fallback: %d\\n", r.PlainFallbacks)
	}
	fmt.Fprintln(w)
	printSyncStats(w, r.Stats)''')
if len(sys.argv)>3 and sys.argv[3]=='report-only':
 Path(sys.argv[2]).write_text(s)
 sys.exit()
one('type syncClientConfig struct {','type syncClientConfig struct {\n\tRequireNative bool')
start=s.index('func syncFile(')
end=s.index('// parseS3URI',start)
m=s[start:end]
old='''	if derr != nil {
		if cfg.Out != nil {'''
assert m.count(old)==1
s=s[:start]+m.replace(old,'''	if derr != nil {
		if cfg.RequireNative {
			return syncStats{}, fmt.Errorf("sync: native delta sync required: %w", derr)
		}
		if cfg.Out != nil {''')+s[end:]
start=s.index('func runSync(')
end=s.index('// 15d.',start)
m=s[start:end]
old='	fs.Parse(args)'
assert m.count(old)==1
m=m.replace(old,'''	requireNative := fs.Bool("require-native", false, "do not fall back to ordinary PutObject when compatible delta sync cannot be discovered")
'''+old)
old='Endpoint: *endpoint, Creds: creds, Region: *region, ContentType: *contentType, Workers: *workers,'
assert m.count(old)==1
m=m.replace(old,old+' RequireNative: *requireNative,')
old='		Workers:     *workers,'
assert m.count(old)==1
m=m.replace(old,old+'\n\t\tRequireNative: *requireNative,')
Path(sys.argv[2]).write_text(s[:start]+m+s[end:])
