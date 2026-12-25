# Held-out plan, fixed before the fetch
Engine: zeros3.go blob e28f0d7fd392a9c6a6cc82ffc4d89bab833c2446. Pin: 6979dffe. Fetched after this commit; nothing is changed afterwards. Lab: code/run.sh, one release arrives at a time, nothing is removed.
- L, large contents: fetch_large.py hold (6 families, 4-5 releases of one or two files), 1 loaded, the rest arrive.
- W, packages: packages.tsv hold (6 npm packages, 5 releases, 1 loaded; fonts are the control inside it).
Names: words (no hint), digests, numbers (control: the pin finds those). Arms pin and new. L: one run per cell; W words and numbers: two.
Expected, new against pin:
1. L, words: store at the end at most 0.75, and within 3% of the pin's under numbers. Digests: not larger than the pin's.
2. W, words: mean store at most 0.95. 3. Numbers, L and W: mean store within 2%, arrival CPU at most 1.05.
4. Words: arrival CPU at most 1.4 of the pin's. 5. Recall (code recall lab on W and L): programs within 3% of those over the best bases of the whole store.
6. Every object exact and deep verify clean in every run.
