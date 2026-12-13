from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('LR808','LR809').replace('lr808','lr809')
s=s.replace('gap := 1200 * time.Microsecond','gap := 2 * time.Millisecond\n\tcount := 650')
s=s.replace('gap = 650 * time.Microsecond','gap = 650 * time.Microsecond\n\t\tcount = 1800')
s=s.replace('i < 320;', 'i < count;').replace('c*320+i','c*2048+i')
s=s.replace('o.TargetBytes = 1024 << 10','o.TargetBytes = 18 << 20')
s=s.replace('narrowed=%d middle=%d size=%d','narrowed=%d one=%d middle=%d full=%d size=%d')
s=s.replace('lr809TwoWorkerWindows.Load(),','lr809StageWorkers[1].Load(), lr809StageWorkers[2].Load(), lr809StageWorkers[4].Load(),')
assert '18 << 20' in s and 'count := 650' in s and '= 1800' in s and 'lr809StageWorkers[2]' in s
Path(sys.argv[2]).write_text(s)
