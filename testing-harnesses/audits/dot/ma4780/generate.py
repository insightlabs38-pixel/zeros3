from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func discoverZeroS3Sync(')
z=s.index('\n// syncSession',a)
d=s[a:z]
old='if resp.StatusCode != http.StatusOK {'
assert d.count(old)==1
d=d.replace(old,'''if busyDiscoveryMA4780 && (resp.StatusCode==http.StatusTooManyRequests||resp.StatusCode==http.StatusServiceUnavailable){
        return syncDiscoveryResponse{},fmt.Errorf("discovery returned status %d: %w",resp.StatusCode,errDiscoveryBusyMA4780)
    }
    '''+old)
s=s[:a]+d+s[z:]
a=s.index('func syncFile(')
z=s.index('if derr != nil {',a)
d=s[a:z]
old='if errors.Is(derr, errPeerNoAnswer) {'
assert d.count(old)==1
d=d.replace(old,'if errors.Is(derr, errPeerNoAnswer)||errors.Is(derr,errDiscoveryBusyMA4780) {')
Path(sys.argv[2]).write_text(s[:a]+d+s[z:]+'''
var busyDiscoveryMA4780 bool
var errDiscoveryBusyMA4780=errors.New("peer capability discovery throttled or temporarily unavailable")
''')
