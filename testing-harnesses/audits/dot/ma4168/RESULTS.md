# MA4168: parse all model names without materializing unused strings

Three complete pinned public Safetensors. The BERT/Llama/T5 recipes have
100/23/110 names and 102/25/112 ops. All ordinary/race direct ranges match
original bytes, exact source-touch identities/order and charged work across
all factors. Corrupt tail and exhausted budget fail before source reads.
Signed range replies exact, with wide controls and six rotated ordinary rounds.

| Small signed batches | Stock→omit names allocations (median) | Stock→omit names allocation bytes |
|---|---:|---:|
| BERT | 6,236→4,447 (−29%) | 5.23→4.89 MB |
| Llama | 5,947→5,446 (−8%) | 5.16→5.12 MB |
| T5 | 8,071→6,126 (−24%) | 5.68→5.47 MB |

Filtered op storage has less consistent marginal benefit: small T5
5.47→5.37 MB, BERT 4.89→4.97 MB; allocation calls are nearly unchanged.
Wide signed allocation bytes are essentially flat. Timing varies, and
the counters do not establish a fleet or release performance effect.

Qualify only the simpler names path on pristine DF110/111 via
[MA4182](../ma4182/PLAN.md), retaining complete name validation and all
names for catalog/full decode. No promotion yet.
