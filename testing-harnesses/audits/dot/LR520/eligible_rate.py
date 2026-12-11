"""A capacity-estimation ambiguity model, not a TCP algorithm or planner change."""
from dataclasses import dataclass
from statistics import median

M=1<<20

@dataclass(frozen=True)
class Lane:
    phase: str
    capacity_mib: int
    offered_mib: int
    outstanding_mib: float
    clients: int
    samples: int

TRACES={
    "application-limited-then-demand":[
        Lane("cold-fast",180,220,18,6,8),
        Lane("limited",180,10,.4,1,12),
        Lane("return-to-demand",180,220,18,6,8),
    ],
    "loss-of-capacity":[
        Lane("cold-fast",180,220,18,6,8),
        Lane("congestion",40,220,18,6,12),
        Lane("recovery",180,220,18,6,8),
    ],
    "single-wide":[
        Lane("cold-fast",180,220,18,6,8),
        Lane("single-wide-slow",35,180,10,1,12),
        Lane("single-wide-fast",180,180,10,1,8),
    ],
    "many-tiny-limited":[
        Lane("cold-fast",180,220,18,6,8),
        Lane("many-tiny",180,38,.3,8,12),
        Lane("return-to-demand",180,220,18,6,8),
    ],
    "unknown-after-idle":[
        Lane("cold-fast",180,220,18,6,8),
        Lane("low-demand-after-change",30,10,.4,1,12),
        Lane("demand-after-change",30,220,18,6,8),
    ],
}

def pieces(estimate,rtt):
    # Model of the current thresholds, without forcing production knobs.
    ahead=max(4*M,min(16*M,2*rtt*estimate))
    span=min(8*M,max(256<<10,estimate*rtt/2)) if estimate>32e6 else 8*M
    return ahead/M,span/M

def trace(lanes,mode,rtt):
    estimate=0.
    for p in lanes:
        values=[]
        for _ in range(p.samples):
            val=min(p.offered_mib,p.capacity_mib)*M
            permit=True
            if mode=="client-count":
                permit=p.clients>=2 or val>estimate
            elif mode=="byte-pressure":
                permit=p.outstanding_mib*M>=max(.5*M,.75*estimate*rtt) or val>estimate
            if permit:
                estimate=val if not estimate else estimate+.25*(val-estimate)
            values.append(estimate/M)
        a,s=pieces(estimate,rtt)
        yield p.phase,p.capacity_mib,p.offered_mib,round(median(values),2),round(estimate/M,2),round(a,2),round(s,2)

def main():
    print("trace rtt_ms sample_rule phase true_MiBs offered_MiBs med_est last_est ahead_MiB piece_MiB")
    for name,lanes in TRACES.items():
        for RTT in (.010,.080):
            for rule in ("all","client-count","byte-pressure"):
                for row in trace(lanes,rule,RTT):
                    print(name,int(RTT*1000),rule,*row)

if __name__=="__main__":
    main()
