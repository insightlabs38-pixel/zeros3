"""Report exact history/storage/read tradeoffs, avoiding false pooled wins."""
import collections,csv,math,sys
m=collections.defaultdict(dict)
for f in sys.argv[1:]:
 for l in open(f):
    a=l.rstrip().split("\t")
    if a[0]!="BOUND":continue
    if a[1]=="family":
        h=a[1:];continue
    r={k:int(x) if x.isdigit() else x for k,x in zip(h,a[1:])}
    m[r["family"]][r["mode"]]=r
if not m:sys.exit("no completed physical lane")
writer=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
writer.writerow(("family","mode","baseline","history_pct","disk_delta","append_pct","survivor_pct","read_p95_ratio",
                 "reads_p95_ratio","actual_latest_reused_delta","selected_hints","predicted_raw_reused",
                 "planning_ms","qualified"))
for group,d in sorted(m.items()):
 for mode,r in sorted(d.items()):
    if mode=="typed-4096":continue
    must="typed-4096"
    if must not in d:continue
    x=d[must]
    ratios=lambda k:r[k]/max(1,x[k])
    a,b,c=map(ratios,("pack_B","survivor_B","cold4k_p95_B"))
    dr=ratios("cold4k_p95_reads")
    qualified=a<=.97 and b<=1.02 and c<=1.05 and dr<=1
    writer.writerow((group,mode,must,f"{(a-1)*100:.4f}",r["pack_disk_B"]-x["pack_disk_B"],f"{(ratios('append_wire_B')-1)*100:.4f}",f"{(b-1)*100:.4f}",f"{c:.5f}",f"{dr:.5f}",r["prior_exact_component_count"]-x["prior_exact_component_count"],r["projected_prior_count"],r["projected_raw_reuse_B"],f"{r['planner_us']/1000:.3f}",int(qualified)))
