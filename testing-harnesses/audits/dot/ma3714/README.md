# MA3714: actual composed price, signed short-range result held

MA3728 retried the failed harness compile without rerunning MA3712.
The exact stock and five-patch engine matched all three authentic-source
fixture hashes, all 13 case identities and all 90 signed responses in
three two-stock paired rounds. Both native and signed tests verify exact
source output; the optimized signed fixture independently asserts the
authority path, with no fallback.

- Large STORED whole (24.69 MB archive): 92.46 to 41.67 MB allocation;
  median 26.3 to 12.7 ms. Small whole was also lower in the native arm.
- 4 KiB STORED edge: 16,777,216 to 4,532 logical plaintext bytes, 16.85 MB
  to 76 KB allocated. Interior 12,335,301 to 4,096 bytes and 12.34 MB to
  8.36 KB. This is internal reader demand, not device or origin traffic.
- Large clipped STORED read halved allocation but slowed from ~10.9 to
  13.9 ms. Another edge control's bytes/demand stayed flat, and time rose.
- Separately optimized signed ZIP whole improved slightly, but every
  short signed median was slower, in some shapes nearly 2x. Allocation
  was mostly flat. Candidate was always in the middle of the sequence,
  and inner sample was two per shape/process. Do not imply a signed
  latency win or infer its cause. MA3746 rotates positions and isolates
  loopback from the direct signed handler before making that decision.
