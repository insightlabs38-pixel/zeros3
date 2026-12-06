# LR102 research inputs

- [Udayashankar et al., Vectorized Sequence-Based Chunking (IEEE TPDS 2026), full author paper](https://cs.uwaterloo.ca/~alkiswan/papers/Vectorized_SeqCDC_TPDS_2026.pdf).
  Work per boundary and stream skipping are separate from physical input
  overhead. Do not substitute its different boundaries here; measure
  native fallback with exactly the current CDC rule.
- [Compute-Efficient Content-Defined Chunking on a Real PIM System (IEEE), publisher](https://xplorestaging.ieee.org/document/11735224/).
  Only the indexed abstract was accessible. It explicitly distinguishes
  segmentation from global boundary finalization. This informs a negative
  gate: independently cut part refs cannot merely be concatenated.
- [Huang et al., Towards Condensed and Efficient Read-Only File System via Sort-Enhanced Compression (FAST 2026), full paper](https://www.usenix.org/system/files/fast26-huang.pdf).
  Its evaluation considers logical read ranges versus physical data
  grouping. Here we keep physical placement unchanged and reduce just
  repeated opens in a serial verified reader.
- [Xia et al., FastCDC (USENIX ATC 2016), full paper](https://www.usenix.org/system/files/conference/atc16/atc16-paper-xia.pdf).
  Boundary selection and minimum chunk distances help explain why part
  seams differ from the canonical full-stream layout. The end-to-end test
  accounts for all actual chunk refs rather than assuming seam equivalence.
