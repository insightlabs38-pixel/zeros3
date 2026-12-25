"""Per successful signed process. Compare controls and CPU, not just rates."""
import sys
from pathlib import Path
print('set arm guestCPUs stealPct beforeCPUms afterCPUms beforeWallms afterWallms cases(MBps,cpuUSop,throttlePct)')
for path in sys.argv[1:]:
    phase=None
    for line in Path(path).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert phase is None
            c=[v['set'],v['arm']]
            rates=[]
            phase=1
        if line.startswith('probe=before'):
            assert phase==1
            ref=v
            phase=2
        if line.startswith('periods='):
            throttle=100*int(v['throttled'])/max(1,int(v['periods']))
        if line.startswith('case='):
            rates.append(f"{v['case']}({v['MBs']},{v['cpuUSop']},{throttle:.1f})")
        if line=='PASS':
            assert phase==2 and rates
            phase=3
        if line.startswith('guestCPUs='):
            assert phase==3 and v['guestCPUs']==v['endCPUs']
            c+=[v['guestCPUs'],f"{100*int(v['stealTicks'])/max(1,int(v['ticks'])):.2f}"]
            phase=4
        if line.startswith('probe=after'):
            assert phase==4
            print(*c,ref['cpuMS'],v['cpuMS'],ref['wallMS'],v['wallMS'],*rates)
            phase=None
    assert phase is None
