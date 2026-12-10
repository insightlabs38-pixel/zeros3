# MA761: Single-allocation metadata keys helped long prefixes only
- Against MA754, original and new key construction produced exact native paged and portable descriptors for real, short and long-prefix names; legacy unchanged. No memo or raw scratch in this comparison.
- Real paged paths allocated bytes 0.986 (13% fewer allocation calls but only 1.4% fewer bytes), CPU 1.012 median. Short allocated bytes 0.988. Long repeated prefix allocation 0.843, CPU 0.844 median and 8/9 wins. Legacy allocated bytes 1.000.
- Real path bytes missed the frozen 3% gate. No candidate. Retain the exact tests if a real workload starts using longer shared prefixes; the long control alone does not justify changing the general decoder.
