# MA1703 | Avoid a full history block through the first 32 historical rows

DF77/78 with the GC portfolio baseline, compare legacy history gather, unconditional 512-row staging, and a 32-row private stack head before staging. All 105 full dry reports and signed live controls match on native stores with 1,024 live roots and 0/4/32/33/700 historical roots.

At 32 historical rows, cumulative allocation was 1,718,408 B legacy, 1,724,136 unconditional, and 1,715,440 stack head. At 33, the full-block cliff remains (1,719,144 / 1,724,624 / 1,725,120 B). At 700, the adaptive arm allocated 2,717,808 B versus 2,905,824 legacy and 2,772,456 unconditional. Timings of the tiny cases are noisy. A tiered first-block holdout on smaller namespaces tests whether the 33-row cliff can be bounded without losing the large-history win. Do not promote a general preferred patch from this experiment alone.
