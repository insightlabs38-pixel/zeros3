"""Independent request-owned cache simulator, stdlib Python."""
from collections import OrderedDict, defaultdict
from dataclasses import dataclass
import argparse, csv, sys

@dataclass(frozen=True)
class Page:
    epoch: int
    digest: str
    level: int
    encoded: int
    charge: int
    fragment: int
    rows: int

class Cache:
    def __init__(self, policy, budget, slots):
        self.which, self.budget, self.slots = policy, budget, slots
        self.live, self.ghost = OrderedDict(), OrderedDict()
        self.byte = self.peak = self.gpeak = 0

    def access(self, digest, epoch, cost):
        if digest in self.live:
            old_epoch, old_cost = self.live[digest]
            assert old_cost == cost
            self.live[digest] = (epoch, cost)
            if self.which == 'lru':
                self.live.move_to_end(digest)
            return True
        if cost > self.budget:
            return False
        if self.which == 'ghost2':
            prev = self.ghost.get(digest)
            self.ghost[digest] = epoch
            self.ghost.move_to_end(digest)
            while len(self.ghost) > 512:
                self.ghost.popitem(last=False)
            self.gpeak = max(self.gpeak, 64 * len(self.ghost))
            if prev is None or prev+1 < epoch:
                return False
        def fits(bytes_used, entries_used):
            return bytes_used+cost <= self.budget and entries_used < self.slots
        if not fits(self.byte, len(self.live)):
            if self.which == 'pin':
                return False
            if self.which.startswith('epoch') or self.which == 'ghost2':
                age = 3 if self.which == 'epoch3' else 2
                cand = [k for k,(last,_) in self.live.items() if epoch-last>=age]
                cand.sort(key=lambda k:self.live[k][0])
            elif self.which == 'minhash':
                # Fixed order derived from already verified high bits
                # of the real digest; no extra randomized seed.
                cand = sorted((k for k in self.live if k > digest), reverse=True)
            else:
                cand = iter(self.live)
            used, occupied = self.byte, len(self.live)
            to_evict = []
            for k in cand:
                used -= self.live[k][1]
                occupied -= 1
                to_evict.append(k)
                if fits(used, occupied):
                    break
            if not fits(used, occupied):
                return False
            for k in to_evict:
                del self.live[k]
            self.byte = used
        self.live[digest] = (epoch, cost)
        self.byte += cost
        assert self.byte <= self.budget and len(self.live) <= self.slots
        self.peak = max(self.peak,self.byte)
        return False

def read(path):
    hs=defaultdict(list)
    for line in open(path):
        if not line.startswith('LR148P '):
            continue
        _,shape,epoch,sha,level,encoded,charged,fragment,rows=line.split()
        hs[shape].append(Page(int(epoch),sha,int(level),int(encoded),int(charged),int(fragment),int(rows)))
    return hs

def replay(pages, policy, budget, slots):
    decode=Cache(policy,budget,slots)
    frag=Cache(policy,budget,slots)
    phits,fhits,miss_rows,miss_bytes,all_frag,physical=0,0,0,0,0,0
    for p in pages:
        physical+=p.encoded
        hit=decode.access(p.digest,p.epoch,p.charge)
        phits+=hit
        if not hit:
            miss_rows+=p.rows
        if p.fragment:
            all_frag+=1
            hit=frag.access(p.digest,p.epoch,p.fragment)
            fhits+=hit
            if not hit:
                miss_bytes+=p.fragment
    return (len(pages),all_frag,physical,phits,fhits,miss_rows,miss_bytes,decode.peak,frag.peak,decode.gpeak+frag.gpeak)

def main():
    p=argparse.ArgumentParser()
    p.add_argument('trace')
    p.add_argument('--partition',choices=['train','holdout','all'],default='all')
    a=p.parse_args()
    traces=read(a.trace)
    assert traces
    w=csv.writer(sys.stdout,lineterminator='\n')
    w.writerow('history budget_kib slots policy page_refs frag_refs physical_bytes page_hits frag_hits rows_decoded frag_bytes_recreated peak_decoded peak_frag ghost_metadata'.split())
    for shape,pages in traces.items():
        if a.partition!='all' and shape.startswith('holdout-')!=(a.partition=='holdout'):
            continue
        for kb in (128,256,512,1024,2048,3072,4096):
            for policy in ('pin','lru','fifo','epoch2','epoch3','minhash','ghost2'):
                stats=replay(pages,policy,kb*1024,64)
                w.writerow([shape,kb,64,policy,*stats])
if __name__=='__main__':
    main()
