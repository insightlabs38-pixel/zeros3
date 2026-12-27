from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('// RecoveryCheck is what check and run report.', '''// RecoveryFollowNotice records local follow behavior without claiming that a
// protected or archive restore reinstated the source association.
type RecoveryFollowNotice struct {
    Bucket string `json:"bucket"`
    Planned bool `json:"planned_follower"`
    Observed bool `json:"observed_follower"`
    LocalOnly bool `json:"local_only"`
}
// RecoveryCheck is what check and run report.''')
one('\tSources     []string \x60json:"sources,omitempty"\x60\n\tChunksIn', '\tSources     []string \x60json:"sources,omitempty"\x60\n FollowState []RecoveryFollowNotice \x60json:"follow_state,omitempty"\x60\n\tChunksIn')
q='\t\tdiff("bucket "+b.Name+" versioning", fmt.Sprint(x.Versioning), fmt.Sprint(b.Versioning))'
one(q,q+'''
        // The capture deliberately leaves follower bindings local; never
        // silently equate restoration of the bucket with restoration of
        // follower fencing or an active upstream relationship.
        if b.Follows||x.Follows{c.FollowState=append(c.FollowState,RecoveryFollowNotice{Bucket:b.Name,Planned:b.Follows,Observed:x.Follows,LocalOnly:true})}''')
Path(sys.argv[2]).write_text(s);subprocess.run(['gofmt','-w',sys.argv[2]],check=True)
