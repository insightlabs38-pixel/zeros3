"""DF200 history-placement economics: parameterized, no live provider-price claim."""
import argparse, dataclasses, json, math, pathlib
from dataclasses import dataclass
@dataclass(frozen=True)
class Charges:
    local: float
    remote: float
    retrieve: float
    get_per_thousand: float=0.
    put_per_thousand: float=0.
    minimum_days: float=0.
    cpu_hour: float=0.
    # Only include an amortized capacity benefit where actually avoidable.
    avoidable_local_fraction: float=1.
    def __post_init__(self):
        if any(not math.isfinite(x) or x<0 for x in dataclasses.astuple(self)) or self.avoidable_local_fraction>1:
            raise ValueError("finite nonnegative prices and fraction <=1 required")

def evaluate(row, cost, residence_days, reads, retrieval_fraction, puts, scale=1.):
    """Compare incremental cost for one resident cohort over its life.
    Reads/puts are total per cohort at this timescale, not per month.
    Retrieval bytes and puts must be measured or explicitly assumed.
    Fixed disk capacity is not a monetary saving when avoidable_local_fraction=0.
    CPU is only a one-time incremental estimate from the actual placement comparison.
    """
    if not all(math.isfinite(x) and x>=0 for x in (residence_days,reads,retrieval_fraction,puts,scale)) or residence_days<=0 or retrieval_fraction>1 or scale<=0:
        raise ValueError("invalid exposure")
    pin,hot,cold=(row[k]*scale/1000 for k in ("pin_mb","hot_mb","cold_mb"))
    months=residence_days/30
    saved=(pin-hot)*cost.local*months*cost.avoidable_local_fraction
    remote=cold*cost.remote*max(residence_days,cost.minimum_days)/30
    cpu=max(row["cpu_new"]-row["cpu_pin"],0)*scale/3600*cost.cpu_hour
    put=puts*scale*cost.put_per_thousand/1000
    get=reads*scale*(row["get_first"]+row["get_middle"])/2*cost.get_per_thousand/1000
    data=reads*cold*retrieval_fraction*cost.retrieve
    increment=remote+cpu+put+get+data-saved
    available=saved-remote-cpu-put
    per_read=cold*retrieval_fraction*cost.retrieve+scale*(row["get_first"]+row["get_middle"])/2*cost.get_per_thousand/1000
    break_even_reads=max(0,available/per_read) if per_read else (math.inf if available>=0 else 0.)
    baseline=pin*cost.local*months
    ratio=(baseline+increment)/baseline if baseline else None
    return dict(saved_local=saved,remote=remote,cpu=cpu,put=put,get=get,retrieval=data,increment=increment,cost_ratio=ratio,break_even_reads=break_even_reads,profitable=increment<0)

def selftest(rows):
    for x in rows:
        old=Charges(.08,.004,.03)
        expected=(x["hot_mb"]*.08+x["cold_mb"]*(.004+.03/(x["gens"]-1)))/(x["pin_mb"]*.08)
        q=evaluate(x,old,30,1,1/(x["gens"]-1),0)
        assert abs(q["cost_ratio"]-expected)<1e-14
        no_saving=evaluate(x,dataclasses.replace(old,avoidable_local_fraction=0),30,1,.3,0)
        assert no_saving["increment"]>0
        short=evaluate(x,dataclasses.replace(old,minimum_days=90),7,1,.3,0)
        plain=evaluate(x,old,7,1,.3,0)
        assert short["increment"]>plain["increment"]
        paid=Charges(.08,.005,.01,.004,.005,30,.15,1)
        a=evaluate(x,paid,90,0,.4,10);b=evaluate(x,paid,90,1,.4,10)
        c=evaluate(x,paid,90,0,.4,10,2)
        assert b["increment"]>a["increment"] and abs(c["increment"]-2*a["increment"])<1e-12
        threshold=a["break_even_reads"]
        if math.isfinite(threshold) and threshold>0:
            assert abs(evaluate(x,paid,90,threshold,.4,10)["increment"])<1e-12
    print("selftest: 6 measured cohorts, algebraic reproduction and monotonicity PASS")

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("--data",default=str(pathlib.Path(__file__).with_name("placement.json")))
    args=parser.parse_args()
    rows=json.load(open(args.data))["rows"];selftest(rows)
    # Every price below is an illustrative parameter, not a provider quote.
    assumptions=[("cheap-remote",Charges(.08,.004,.03,.004,.005,90,.15,1)),
                 ("owned-disk",Charges(.015,.004,.03,.004,.005,90,.15,1)),
                 ("fixed-capacity",Charges(.08,.004,.03,.004,.005,90,.15,0)),
                 ("short-retention",Charges(.08,.018,.0,.004,.005,30,.15,1))]
    for title,p in assumptions:
        print("\n",title)
        for row in rows:
            # Five optimistic and cautious read/put arms, preserving actual GET
            # counts per sampled export. Cohort PUT count unknown: 1..32.
            for days in (7,30,90):
                panel=[evaluate(row,p,days,reads,fraction,puts) for reads,fraction,puts in [(0,0,1),(1,1/(row["gens"]-1),1),(1,1.,32),(8,.25,32),(16,1.,32)]]
                print(row["name"],days,"favorable arms",sum(x["profitable"] for x in panel),"/5","ratio range",round(min(x["cost_ratio"] for x in panel),3),round(max(x["cost_ratio"] for x in panel),3),"break-even read count optimistic",round(panel[1]["break_even_reads"],3))
if __name__=="__main__":main()
