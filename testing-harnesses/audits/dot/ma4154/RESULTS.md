# MA4154: weighted variable widths do not beat simple fixed choices

Native standalone Go frame archives and actual allocated ext4 bytes, exact full
and held-out reads, independently reopened. All 18 arm rows and three family
witnesses agree in ordinary/race. No native serving change.

- OLMo adaptive mixed saves **4 KiB** over all fixed archives, but fixed16
  wins on all three held encoded-byte totals. Mixed consumes 2.73× as many
  scatter bytes while using **366 vs 792** calls on wide reads; fixed64
  needs only 216 wide calls and 2.6% more wide input than mixed.
- Pythia's adaptive choices all collapse to fixed256; fixed64 saves 73%
  scatter bytes while adding 49,152 allocated bytes. Fixed16 cuts scatter
  bytes further but adds 61,440 B versus fixed256 and raises wide calls
  from 72 to 792. This is a pricing tradeoff, not a timing result.
- Smol adaptive mixed ties fixed64 on allocation and slightly lowers scatter
  and wide bytes, but raises wide calls from 216 to 263 and costs 8.3% more
  clustered input. Fixed16 needs far fewer scatter bytes at only 4 KiB more
  resident space.

Hold the per-tensor dynamic program. Favor a measured small portfolio of fixed
modes rather than learning page lists from these three tiny samples. An eventual
objective must price actual cache reuse and reader service demand, not just
the training mix or constant per-frame overhead used here.
