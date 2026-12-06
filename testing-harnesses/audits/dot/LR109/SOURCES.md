# Primary literature used

- [ACOS, FAST 2026](https://www.usenix.org/system/files/fast26-baron-updated.pdf),
  §3.3: separate object integrity checks from on-disk container/segment
  checks. Neither a trusted pack location nor its encoded record size
  establishes the requested logical CAS object.
- [Advancing Data Integrity in Linux, FAST 2026](https://www.usenix.org/system/files/fast26-gupta.pdf),
  §§2, 4–5: follows protection information through the I/O stack and
  compares filesystem costs of different checksum placement. Unlike
  device-level protection, this experiment must still verify the CAS
  content digest over the exact decoded bytes.
- [Selective On-Device Execution of Data-Dependent Read I/Os, FAST 2025](https://www.usenix.org/system/files/fast25-park.pdf),
  §§2–3: moving computation can reduce transferred buffers but is not
  automatically faster under latency or hardware constraints. Transfer
  only the separation of data read from data retained, not device offload.
- [Borg full verification documentation](https://borgbackup.readthedocs.io/en/stable/usage/check.html)
  distinguishes structural/segment checks from fully decoding and
  verifying content. Apply that same distinction when defining a
  retained-byte optimization; do not take the lighter integrity path.
