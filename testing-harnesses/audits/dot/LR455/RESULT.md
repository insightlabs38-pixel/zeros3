# LR455: an origin reserve needs a scan-only control

[Hu et al. (NSDI '26)](https://www.usenix.org/system/files/nsdi26-hu-chaolei.pdf)
distinguish burst-driven congestion from scheduling overhead at low load;
their separate token bucket is not the fixed slot reserve here.
[Jiang et al. (NSDI '25)](https://www.usenix.org/system/files/nsdi25-jiang.pdf)
likewise separate bandwidth isolation from capacity. [MA1244](../MA1244/RESULT.md)
priced both sides of reserving an origin slot: steadier foreground tails in
these mixed traces, and a slower scan-only lane against charge-only at
unchanged GET count. A production reserve would need a foreground marker
that comes from the internal reader path, since both workloads can use
the same remote object.

The [shared summarizer](summarize_mixed.py) reproduces the paired ratios
from the native logs. A different deployment model such as
[Pang and Wang's replay isolation](https://cs.purdue.edu/homes/csjgwang/pubs/SIGMOD26_RaaS.pdf)
is an architectural contrast, not an implication of this local result.
