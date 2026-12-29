"""From CF, compare fixed native blocks under three execution strategies.
Generate the fused arm from the previous column experiment verbatim."""
from pathlib import Path
import sys,subprocess
d=Path(__file__).parent
src=subprocess.check_output([sys.executable,d/'columns.py','zeros3.go',d/'columns.go.txt'],text=True)
def body(tag):
    a=src.index(tag)
    return src[a:src.index('\n}',a)+2]
s=src[:src.index('func (d *scDecoder) cursor(')]
print(s)
print(body('func (d *scDecoder) replay(').replace(' replay(', ' scheduled(').replace('replayCopy(', 'scSchedule('))
print((d/'schedule.go.txt').read_text())
bench=(d/'columns.go.txt').read_text()
bench=bench.replace('cursor','scheduled').replace('[]int{0,1,2,2,1,0,1,0,2}','[]int{0,1,2, 0,1,2, 1,2,0, 2,0,1, 2,1,0, 1,0,2, 0,2,1}')
bench=bench.replace('for _,k:=range','for turn,k:=range').replace('arm=%s bytes','turn=%d arm=%s bytes').replace('",modes[k],n,','",turn,modes[k],n,')
print(bench)
