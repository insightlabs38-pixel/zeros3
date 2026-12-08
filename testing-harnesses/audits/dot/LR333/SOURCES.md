# Primary source access and applicability
Full public proceedings PDFs were retrieved, converted to searchable text, and checked against PAPERS.sha256. None are bundled.

| Source | Methods read | Reason for local design | Not transferred |
|---|---|---|---|
| Wang, Du, Yang, Wu, Liu & Wu, [CoFS](https://www.usenix.org/system/files/fast26-wang-li.pdf), FAST 2026 | §3.2 format, §3.3 data path, §4 evaluation | Sparse host files can mirror remote read-only bytes without eager hydration | Their kernel/FUSE interception, filesystem hash index and container-start figures |
| Li, Guo, Fan et al., [Merlin](https://www.usenix.org/system/files/osdi26-li-liujia.pdf), OSDI 2026 | §4 characterization, §5 design, §6.1 metadata overhead | Recency at one cache unit does not proxy reuse at another; evaluate at multiple capacities | Their trained state and absolute throughput; the construction assumes equal-size objects in its exposition |
| Xia, Nixon, Marthen, Bhandari & Yang, [Learning-Augmented Heuristics](https://www.usenix.org/system/files/osdi26-xia.pdf), OSDI 2026 | §2.3–2.4 objective granularity, §4 S4-FIFO, §5.1 methodology | Fix the objective and report A/A, worst-lane behavior and per-policy overhead | Their trained classifier and mean miss-ratio numbers |
| Wong, Wu, Molder et al., [Baleen](https://www.usenix.org/system/files/fast24-wong.pdf), FAST 2024 | §3.1 backing workload definition, §§3.4–3.6 episodes and prefetch, §5.1 evaluation | Jointly report upstream bytes/GETs and cache writes or local reclaim work | Disk-head time and flash wear cannot be inferred from Loopback S3 plus an ext4 guest |
