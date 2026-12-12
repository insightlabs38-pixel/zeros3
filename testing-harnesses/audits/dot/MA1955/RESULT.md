# MA1955: Word-wise zero verification shrinks false-probe cost

Same proof as MA1953, using four bounded word loads per block
before checking the residual bytes. No zero claim is made from
the cheap probes alone. Five controls, each exact in memory
and via ReaderAt, with four rotated repetitions.

| Stream trace | Stock CPU ms | Word verifier CPU ms |
|---|---:|---:|
| Sparse file with source patches | 227.98 | 173.28 |
| Previously expensive false probes | 209.77 | 221.23 |
| Nonzero near every page group end | 225.63 | 224.42 |
| Ordinary archive | 210.80 | 205.79 |

The in-memory sparse scan improved 52.27→26.70 ms, but ordinary
in-memory medians regressed in this trial. The merged guard can
affect compilation of the hot rolling loop. Test a separate
wrapper retaining the incumbent loop before selecting anything.
