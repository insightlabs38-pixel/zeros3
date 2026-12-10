# MA997: serialized compact unit maps through native signed replay

Base: qualified MA994 single map, with no old ordered slice. The flat and radix builders verify exact full keys, have bounded build paths and fall back to stock on unsupported address spans or build failure. Cache charge is unchanged. Both arms actually built compact tables on stock Go ELF and Windows gofmt PE. Eight native whole reconstructions (each arm and image), 1,280 timed signed native reads, 160 warm primers, roster membership, zero-key, and wide-span fallback passed.

| Fresh representation cache | Flat exact | Radix exact | A/A stock |
| --- | ---: | ---: | ---: |
| ELF small-range allocation vs baseline | 0.636–0.661× | 0.604–0.629× | 0.996–1.000× |
| PE small-range allocation vs baseline | 0.801–0.822× | 0.794–0.816× | 0.999–1.008× |
| ELF small-range wall vs baseline | 0.740–0.838× | 1.243–1.269× | 0.944–1.059× |
| ELF 2 MiB code-range wall vs baseline | 1.185× | 1.055× | 1.037× |

Warm sizes were effectively constant. Radix loses ELF fresh small latency and PE fresh full-prefix; hold it. Flat provides a material fresh allocation signal, but the fresh wide slowdown requires a new independent paired run. It stores 207,520/45,472 row bytes for ELF/PE, not total cache heap; no cache-budget reduction is claimed. Next quantify residency and memory, separately from the wide confirm. No production default, persistent format or storage policy changed.
