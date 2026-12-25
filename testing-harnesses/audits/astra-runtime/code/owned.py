"""Per-process high water across explicit buffer checkouts. A shared loan
counts once until released. Includes active serial and piped readers.
Ignore process address space, idle caches and kernel pages here. newB/op
counts only backing buffers allocated at getRunBuf. excessB/op counts
checkout capacity above the would-be class, including repeated loans."""
from pathlib import Path
import sys
print('set case arm checkedOutPeakMiB peakTasks newBop excessBop deniedOp liveStartB liveEndB tasksStart tasksEnd sampledHighMiB scavengedMiB')
for file in sys.argv[1:]:
    arm=group=split=rss=scav=None
    for line in Path(file).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert not arm
            arm,group=v['arm'],v['set']
        if line.startswith('split='):
            assert v['split']==arm
            split=v
        if line.startswith('samples='):
            rss=int(v['highKiB'])/1024
        if line.startswith('phase=') and v['stage']=='scavenged' and v['phase']!='setup':
            scav=int(v['rssKiB'])/1024
        if line.startswith('case=') and split:
            n=int(v['case'].split('/')[-1])
            assert rss and scav
            print(group,v['case'],arm,round(int(split['highB'])/2**20,2),split['peakTasks'],
                  *(round(int(split[k])/n,2) for k in ['newB','excessB','denied']),
                  *(split[k] for k in ['live0','live1','tasks0','tasks1']),round(rss,2),round(scav,2))
            split=rss=scav=None
        if line=='PASS':
            assert arm and not split
            arm=None
    assert not arm
