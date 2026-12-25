"""Receiver-only serialized transfer sensitivity; no network or throughput claim."""
import re,sys,csv
from decimal import Decimal
from pathlib import Path
def seconds(s):
    parts=re.findall(r'(\d+(?:\.\d+)?)(ns|µs|us|ms|s|m)',s)
    scale={'ns':Decimal('1e-9'),'µs':Decimal('1e-6'),'us':Decimal('1e-6'),'ms':Decimal('1e-3'),'s':Decimal(1),'m':Decimal(60)}
    assert parts and ''.join(a+b for a,b in parts)==s
    return sum(Decimal(a)*scale[b] for a,b in parts)
def rows(path):
    for line in Path(path).read_text().splitlines():
        if 'family=' not in line or 'reference_input=' not in line:continue
        d=dict(re.findall(r'([A-Za-z_]+)=([^ ]+)',line))
        arm=d.get('arm','full' if d.get('delta')=='false' else 'direct')
        yield d['family'],arm,int(d['reference_input']),seconds(d['wall']),seconds(d['receiveCPU'])
def model(family,arm,full,trial):
    bn,bw,bc=full
    n,w,c=trial
    saved=bn-n
    excess=w-bw
    break_even=Decimal(saved)*8/Decimal(1_000_000)/excess if saved>0 and excess>0 else None
    return family,arm,saved,excess,c-bc,break_even
if __name__=='__main__':
    assert seconds('1.564941977s')==Decimal('1.564941977')
    assert seconds('1m2.3s')==Decimal('62.3')
    assert model('x','a',(2_000_000,Decimal('1'),Decimal('1')),(1_000_000,Decimal('2'),Decimal('1')))[-1]==8
    assert model('x','a',(2,Decimal('1'),Decimal('1')),(1,Decimal('1'),Decimal('1')))[-1] is None
    writer=csv.writer(sys.stdout)
    writer.writerow(['source','family','arm','saved_bytes','extra_receiver_wall_s','extra_receiver_cpu_s','receiver_only_serialized_crossover_mbps','delta_minus_full_wall_10Mbps','delta_minus_full_wall_100Mbps','delta_minus_full_wall_1Gbps'])
    for p in sys.argv[1:]:
        full={}
        data=list(rows(p))
        for family,arm,n,w,c in data:
            if arm=='full':full[family]=(n,w,c)
        for family,arm,n,w,c in data:
            if arm=='full':continue
            row=model(family,arm,full[family],(n,w,c))
            writer.writerow([Path(p).parent.name,*row,*[row[3]-Decimal(row[2])*8/Decimal(m*1_000_000) for m in (10,100,1000)]])
