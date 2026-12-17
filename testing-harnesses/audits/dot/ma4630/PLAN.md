# MA4630: native packed survivor replacement under bounded overlap

Compare replacing one, two, four, eight, or all eligible scratch source
packs as one transaction on actual ext4. Begin with the same survivor
sets and same active-source allocation. For each transaction, build and
fsync exact replacement packs, then verify every retained record before
removing old scratch files. Record peak regular-file allocated bytes,
final allocation, number of outputs and logical write bytes. Old source
files are disposable fixture files, never real repair artifacts. This
does not claim native live publication or crash recovery.
