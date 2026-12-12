# MA2013: deep verification versus persistent demand residency
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`; actual signed
remote backend and full deep verify. Warmed two signed 4 KiB reads,
reopened to establish zero GETs, verified, then reopened and read them
again. Three rotated pairs; exact signed bytes and deep verify pass
in all 18 runs.

- Fits in 4 MiB: stock used 7 GETs / 3.63 MB. Disabling scanner seed
  or all persistent writes took 40 GETs / 7.03–7.16 MB. All modes
  preserved the demand pages.
- 14-object trace at 2 MiB: stock wrote 1,846–1,861 pages during verify
  and displaced both demand pages. Skipping scanner disk seed alone
  still displaced them. Skipping all persistent writes preserved both
  (zero vs 32,768 reopened remote bytes), but increased verify wire
  about 1.2–2.2 MB. It avoided writes but didn't save total remote bytes.

Test-only gates, no change to validation or defaults. Next experiment:
stock admission when space is available but prevent verification
from evicting already resident pages. Prefer workload evidence over
a blanket suppression policy. The patched test engine is not a
production patch.

Copy this test to pinned Go package and run the Python generator on a
temporary copy of zeros3.go; then:
`go test -short -v -run '^TestMA2013VerifyDiskAdmissionAndHotDemand$' -count=1`.
