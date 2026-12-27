# Actual durable wide multipart part LIST detachment: held

Dense 4096 and sparse 1536 native durable parts, exact first/middle/late/missing/zero pages against native ListPartsPage; actual replacement after detaching retained exact original snapshot, later current page/reopen/deep all match. Six alternating pairs, each 64 calls, normal reference0. Median stock→detached wall / held-lock / allocated B:

| Fixture/marker | Wall ms | Held lock ms | Alloc B |
|---|---:|---:|---:|
|dense 0|19.300→27.089|19.256→5.922|2621440→4718592|
|dense 2048|10.896→16.501|10.860→5.242|2621440→4718592|
|dense 4076|2.999→4.629|2.972→4.520|2107392→4204544|
|sparse 0|6.586→8.843|6.555→1.409|1310720→2269184|
|sparse 4608|4.086→4.788|4.057→1.458|1204224→2162688|
|sparse 9196|.970→1.027|.947→.997|788480→1746944|

Detached tuple capture yields big lock relief on first/mid pages, but all complete service medians regress and allocation rises, late pages don't benefit. Do not adopt this unconditionally. One candidate worth pursuing is preflight-select on dense eligible keys only, using immutable pointer snapshots after exact native number identity proof, not assuming a new permanent bitmap. A concurrent fixed offered-load writer tail panel is necessary before any tradeoff decision. No default.
