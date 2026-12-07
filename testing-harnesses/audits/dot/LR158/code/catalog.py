"""Finite catalog generation model; not a synchronization implementation."""
import csv
import sys
from collections import defaultdict, Counter
from itertools import product
from dataclasses import dataclass

EVENTS=('publish','drop','replace','sync-error-after-publish','sync-error-after-drop','mutable-toggle','no-visible-change')
POLICIES=('same-open-identities','acked-only-epoch','two-bit-visible-epoch','four-bit-visible-epoch','exact-visible-epoch','atomic-reference')

@dataclass(frozen=True)
class State:
    base: int=1
    extra: bool=False
    active: bool=False
    epoch: int=0
    acknowledged: int=0
    def catalog(self):return self.base,self.extra
    def answers(self):return self.catalog(),self.active

def transition(s,e):
    b,x,y,g,a=s.base,s.extra,s.active,s.epoch,s.acknowledged
    changed=False;ack=True
    if e in ('publish','sync-error-after-publish'):
        changed=not x;x=True;ack=e=='publish'
    elif e in ('drop','sync-error-after-drop'):
        changed=x;x=False;ack=e=='drop'
    elif e=='replace':
        changed=True;b+=1
    elif e=='mutable-toggle':
        y=not y
    return State(b,x,y,g+int(changed),a+int(changed and ack))

def validate(name,first,last):
    if name=='same-open-identities':return first.catalog()==last.catalog()
    if name=='acked-only-epoch':return first.acknowledged==last.acknowledged
    if name=='two-bit-visible-epoch':return first.epoch%4==last.epoch%4
    if name=='four-bit-visible-epoch':return first.epoch%16==last.epoch%16
    if name=='exact-visible-epoch':return first.epoch==last.epoch
    assert name=='atomic-reference'
    return True

def run():
    count=defaultdict(Counter); first_bad={}
    for length in range(7):
        for events in product(EVENTS,repeat=length):
            s=[State()]
            for e in events:s.append(transition(s[-1],e))
            possible={t.answers() for t in s}
            for at,t in enumerate(s):
                candidate=s[0].catalog(),t.active
                for policy in POLICIES:
                    c=count[length,policy];c['samples']+=1
                    if policy=='atomic-reference':
                        c['coherent']+=1
                    elif not validate(policy,s[0],s[-1]):
                        c['unavailable']+=1
                    elif candidate in possible:
                        c['coherent']+=1
                    else:
                        c['mixed']+=1
                        first_bad.setdefault(policy,(at,events))
    for (n,k),c in count.items():
        assert c['samples']==sum(c[v] for v in ('coherent','mixed','unavailable'))
    assert all(c['mixed']==0 for (n,k),c in count.items() if k in ('exact-visible-epoch','four-bit-visible-epoch','atomic-reference'))
    return count,first_bad

if __name__=='__main__':
    counts,examples=run()
    wr=csv.writer(sys.stdout,lineterminator='\n')
    fields=('samples','coherent','mixed','unavailable')
    wr.writerow(('steps','policy',*fields))
    for (n,k),c in sorted(counts.items()):wr.writerow((n,k,*(c[f] for f in fields)))
    for k,(at,es) in sorted(examples.items()):print(k,'capture_at='+str(at),'|'.join(es),file=sys.stderr)
