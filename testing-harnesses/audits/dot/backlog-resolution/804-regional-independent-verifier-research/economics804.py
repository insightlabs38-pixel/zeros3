from itertools import product
import csv,sys
out=csv.writer(sys.stdout);out.writerow(("data_GiB","avg_pack_MiB","throughput_MiBps","assumed_hourly","external_transfer_per_GiB","setup_cost","compute_hours","compute_cost","avoided_outer_egress","net_difference","break_even_external_GiB_rate"))
for b,avg,bw,rate,external,setup in product((10,100,1024,10240),(8,64),(50,250,750),(.05,.2,1.0),(0,.02,.09),(.05,)):
    hours=b*1024/bw/3600;cost=setup+hours*rate;savings=b*external
    out.writerow((b,avg,bw,rate,external,setup,round(hours,6),round(cost,6),round(savings,6),round(savings-cost,6),round(cost/b,7)))
