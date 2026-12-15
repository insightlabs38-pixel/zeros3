from pathlib import Path
import json
import re
import subprocess
import tempfile
import sys
root=Path(__file__).resolve().parents[1]
p=root/'run-tools/recover-df9798.py'
local_case = len(sys.argv) == 2
with tempfile.TemporaryDirectory() as d:
    d=Path(d);spec=d/'manifest.json';overlay=d/'overlay.json'
    fake = [{'to':f'ma9000/input-{i:05d}','from':'unused','ref':'a'*40,'sha':'0'*40} for i in range(1201)]
    spec.write_text(json.dumps(fake))
    overlay.write_text('{"inputs":{}}')
    prefix=[sys.executable,str(p),'--spec',str(spec),'--overlay',str(overlay),'--overlay-ref','a'*40,'--plan-only']
    def call(*a):
        return subprocess.run(prefix+list(a),capture_output=True,text=True,cwd=d)
    assert call().returncode==2, 'old default must remain bounded'
    assert call('--shard','0/2').returncode!=0
    assert call('--shard','3/2').returncode!=0
    assert call('--shard','1/17').returncode!=0
    a,b=[call('--shard',f'{i}/2') for i in (1,2)]
    assert [x.returncode for x in (a,b)]==[0,0]
    assert '601 files' in a.stdout and '600 files' in b.stdout
    assert all('1201 selected files' in x.stdout for x in (a,b))
    assert call('--shard','1/1').returncode!=0
print('MA3505 exact: over-cap defaults stay bounded; 1,201 synthetic paths split 601+600')
if local_case:
    ref=sys.argv[1]
    assert re.fullmatch(r'[0-9a-f]{40}',ref)
    prefix=[sys.executable,str(p),'--overlay','recovery-pack-audit/queue-inputs.json','--overlay-ref',ref,'--df104105-only','--check-only']
    counts=[]
    for suffix in ([],['--shard','1/2'],['--shard','2/2']):
        a=subprocess.check_output(prefix+suffix,text=True,cwd=root)
        line=a.strip().splitlines()[-1]
        counts.append(int(re.search(r': (\d+) files$',line)[1]))
        print(line)
    assert counts[0]==sum(counts[1:])
