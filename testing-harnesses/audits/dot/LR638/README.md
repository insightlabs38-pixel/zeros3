# LR638: historical promotion, then physical placement

Built the three ext4 historical release stores used by LR636.
Used the existing administrative restore-version operation to
promote the oldest version of one part. This is not a versionId
request through the S3 surface. Then read the new current object
through signed GET and checked every byte.

All three fixtures show the same immediate behavior: promotion
itself made zero remote requests, but the first signed whole read
of the promoted 685,073-byte part fetched one remote range
(688,128 bytes). After ordinary tier rebalance, the same exact
read fetched zero remote bytes. Deep reachability remained clean.
The post-promotion rebalance produced one new remote pack in each
fixture and raised local allocated file blocks just 8 KiB.
That is the immediate local effect, not the full network/write cost
of rewriting a mixed cold pack or a recommendation to run
rebalance after every promotion.

Reproduce like LR636 using LR638_EXT4 and the
TestLR638ReadPromotedHistoryBeforeAndAfterPlacement Go target.
