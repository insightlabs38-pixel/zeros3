from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a=s.index('func planReplication(');b=s.index('\n// executeReplicationPlan',a)
f=s[a:b]
a0=f.index('skip := cfg.IfUnchanged && exists && equivalent')
b0=f.index('\n\t// wouldTransferBytes',a0)
f=f[:a0]+'''skip := cfg.IfUnchanged && exists && equivalent
	if skip {
		// The ordered rows are sufficient for the skipped operation's stats.
		return replicationPlan{
			cfg: cfg, desc: desc, srcDiscovery: srcDiscovery, destDiscovery: destDiscovery,
			plan: syncPlan{ordered: desc.Chunks,logicalBytes: desc.Size}, missing: map[string]bool{}, pre: pre,
			destExists: exists, destETag: etag, action: action, skip:true,
		},nil
	}

	plan := buildDescriptorSyncPlan(desc.Chunks, desc.Size)
	missing, err := negotiateSyncMissing(cfg.Dest, destDiscovery, plan.unique)
	if err != nil {
		return replicationPlan{}, fmt.Errorf("replicate: %w", err)
	}
'''+f[b0:]
p.write_text(s[:a]+f+s[b:])
