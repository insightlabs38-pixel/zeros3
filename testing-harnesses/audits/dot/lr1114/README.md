# LR1114: checkpoint reuse and publication have different durability needs

[CrashMonkey/B3 (OSDI '18)](https://www.usenix.org/conference/osdi18/presentation/mohan)
motivates testing persistence cuts explicitly instead of treating all
process interruption tests as power-loss tests. The
[Metadata Write-Once filesystem work (OSDI '25)](https://www.usenix.org/conference/osdi25/presentation/pan)
optimizes synchronous metadata below the filesystem boundary; it is
not a reason for ZeroS3 to elide a required ext4 directory sync.

Source trace on DF119 distinguishes restoreCopy's checkpoint from final
reader publication: the retry re-hashes named file bytes and recopies
missing or mismatched files, but the final syncTree still fsyncs
nested directories before rename and destination-parent fsync. The
small model enumerates visibility and digest validity independently.
A fsynced checkpoint alone does not justify trusting its named prefix;
a durable final root rename alone does not make nested directory names
durable. This is a deliberately conservative persistence abstraction,
not an ext4 test, probabilities, or a proof of local-recall/owner mode.
MA4568 retains every nested fsync and changes only listing overhead.
