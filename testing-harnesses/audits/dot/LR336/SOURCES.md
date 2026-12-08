# Primary source access and applicability
Full public proceedings PDFs were retrieved and converted to searchable text; exact checksums are in INPUTS.sha256. Device and kernel assumptions differ from ZeroS3.

| Source | Methods read | What informs the measurement | Limit |
|---|---|---|---|
| Pan, Xia, Zhang et al., [WOFS / WOLVES](https://www.usenix.org/system/files/osdi25-pan.pdf), OSDI 2025 | §3.1 ordered I/O, §4.2 package layout, §4.4 reclamation | Distinguish logical ordering points from total eventual bytes | PM/CXL assumptions are not hard-disk or ext4 guarantees |
| Cui, Wang, Chen & Shao, [F2FSJ](https://www.usenix.org/system/files/osdi25-cui.pdf), OSDI 2025 | §3.2 epochs, §3.4 non-blocking commit, §§5.1–5.4 experiments and recovery | Price journal work, checkpoint work and recovery separately | Kernel F2FS out-of-place updates are unlike JBD2 or Go application journal I/O |
| Kim, Lee, Koo et al., [Oxbow](https://www.usenix.org/system/files/osdi26-kim-jongyul.pdf), OSDI 2026 | §4.3 staging/split journal, §4.5 recovery, §6.3 ablation | A delayed checkpoint can move rather than eliminate work; count post-return drain | Requires an offloaded device/staging protocol and different failure domain |
| Jia, Jiang & Xiong, [CetoFS](https://www.usenix.org/system/files/fast26-jia.pdf), FAST 2026 | §4 concurrency ordering, §5 failed/committed atomic I/O, §6 evaluation | Separate synchronous durable acknowledgement from asynchronous checkpoint | RDMA, disaggregated NVMe and userspace target support are absent here |
