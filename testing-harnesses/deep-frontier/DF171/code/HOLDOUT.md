# Held-out plan, fixed before the fetch
Engine: zeros3.go blob 2e5a1de69c5d3a3d5236e51984471ec51750b48a. Pin: ca04c184. Sets `hold` and `holdx` of packages.tsv, newest plain releases, fetched after this commit; nothing is changed afterwards.
Arms pin and new, two rounds each, one run at a time, alternating (pin new new pin). Lab: code/run.sh, forced whole-store slice at the end (LAB_SWEEP=1).
- A broad: hold, 6 releases of 24 packages; first 3 loaded, 12 arrivals, 3 kept.
- B shared code: holdx (one monorepo), 7 releases; first 2 loaded, 24 arrivals, 3 kept.
- C nothing removed (control: the pin never sweeps there): holdx, 2 loaded, 16 arrivals, all kept.
Expected, new against pin (means of the rounds):
1. A: CPU of the arrivals at most 0.35. 2. B: at most 0.8. 3. C: at most 1.15 (a changed family is looked at once more).
4. Mean store without the cache within 2% in A, B and C. 5. Store and cache together at most +15%. 6. CPU of a restart without a change at most 0.1.
7. Every object exact, deep verify clean, in every run.
