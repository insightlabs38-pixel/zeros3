# MA3876: wide CAR index sorting and owned array copy
Two codecs, mixed digest widths, explicit duplicate ties, nonmutating
helper callers and four public CAR analyses produced exact bytes
normal/race. Typed generic sorting compares all emitted fields;
equal comparator keys have identical emitted bytes. Only callers
that own their assembled records can skip the stabilizing copy.

65,536-row combined sorted-only median 85.83→27.75 ms and
15.97→13.34 MB allocated; multihash 83.42→28.44 ms and
15.97→13.34 MB. All seven paired times improved in both.
Typed sort alone provides most time savings and the owned path
provides the large allocation reduction. 4,096-row combined
arms also won both codecs 7/7. At 24 rows one codec was mixed,
so limit clean trial to at least 4,096.

These are index-only measurements on generated wide data, not
signed request throughput or a prevalence claim. MA3896 stages
wide native and public signed control and does not include
the MA3868 digest-borrow experiment.
