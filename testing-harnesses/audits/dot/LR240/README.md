# LR240: a token-only elapsed-cost model misses wide compiled frames

LR239 found that exact profiling counts the right components, but its elapsed-cost prediction can still differ sharply from served timing. Isolate native coded-frame replay and full digest on exact MA451 using in-memory verified source bytes. Seven measured samples per frame, shuffled across frames (one warmup), with exact output hash every time. This directly tests the replay CPU part of the model; it omits object open, cache and CAS/file fetching. Linux/amd64, pinned Go 1.27, two Go execution threads allowed. Not a media or signed-request benchmark.

Train only on 52 coded Lua/nginx frames; hold out all 43 coded zlib frames with no refit. The stock estimate is 40 ns per token. Compare a refit token coefficient and a nonnegative fit using tokens, output bytes and program bytes, calculated independently from the measured logs.

| Estimator | Train median / p95 relative error | zlib holdout median / p95 error | zlib sum estimate / actual |
|---|---:|---:|---:|
| Stock token rate | 8.3% / 34.8% | 18.4% / 163.0% | 1.89× |
| Fitted token rate | 3.5% / 24.4% | 12.9% / 142.7% | 1.75× |
| Fitted tokens, bytes, program | 2.8% / 11.3% | 12.0% / 64.1% | 1.31× |

Output width and program length carry useful work information beyond token count. Fitting more terms helps on zlib rather than just cleaning up the training fit, but meaningful tail error remains even after controlling actual frame bytes. Keep the stock coefficients for now; the graph's exact component membership is a separate result. Test the frozen estimators on a fourth signed release family, especially differently sized frames, before recommending a new model.

Run the included Go test with the LR222 and LR236 exact input archives and LR232 compiler helper on the matched DF49+MA451 source, then `python3 code/analyze.py evidence/native.log`. No engine patch in this unit.
