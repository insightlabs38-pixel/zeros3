from pathlib import Path
import json
import subprocess
import sys
import tempfile
script=Path(__file__).resolve().parents[1]/'run-tools/paired-native-metrics.py'
with tempfile.TemporaryDirectory() as d:
    receipt=Path(d)/'fixture.log'
    base=['test mode=0 round=0 ns=8 gc=0','test mode=1 round=0 ns=4 gc=0',
          'test mode=0 round=1 ns=6 gc=1','test mode=1 round=1 ns=3 gc=1']
    extended=base+['test mode=2 round=0 ns=5 gc=0','test mode=2 round=1 ns=4 gc=0']
    def invoke(rows, *args):
        receipt.write_text('\n'.join(rows)+'\n')
        return subprocess.run([sys.executable,str(script),str(receipt),'--marker','test',
                               '--metric','ns','--metric','gc',*args],encoding='utf-8',capture_output=True)
    x=invoke(extended,'--compare','1','--expected-pairs','2')
    assert x.returncode==0 and 'repeat_baseline' not in json.loads(x.stdout)[0]['ns']
    x=invoke(extended,'--compare','2','--repeat-baseline','1','--expected-pairs','2')
    assert x.returncode==0 and json.loads(x.stdout)[0]['ns']['repeat_baseline']=={
      'median':3.5,'candidate_lower_than_both':0,
      'baseline_over_repeat_min':2.0,'baseline_over_repeat_max':2.0}
    assert json.loads(x.stdout)[0]['gc']['repeat_baseline']['baseline_over_repeat_min']==1
    assert invoke(extended[:-1],'--compare','2','--repeat-baseline','1').returncode!=0
    assert invoke(extended,'--compare','2','--repeat-baseline','1','--expected-pairs','3').returncode!=0
    assert invoke(extended+[extended[-1]],'--compare','2','--repeat-baseline','1').returncode!=0
    assert invoke(extended,'--compare','2','--repeat-baseline','0').returncode!=0
print('MA3490 exact: A/B compatibility, strict indexed repeats and positive pair count')
