# Recovery and forward qualification

Historical baseline: 097a411a83bf7e7a323ddc16d3c9f05e929b0b40 (engine blob ad201b7b62de76304dc5e85d80a3d9c9cb400a08). Forward baseline: 12935983542a73d42cc53c696f36db25150b46e1 (engine blob 69fe59f69f83f946e624d04e9aa0627115785280). The MA1106 and MA1112 functional hunks independently dry-applied at zero fuzz to the forward pin. Not a producer-stamp, build, or native qualification.

The [recovery runner](resume-validation.sh) uses the same frozen baseline and committed recipes; no MA1118 timing is repeated. Regenerated wide Parquet, pinned narrow SST LZ4HC and V2+Brotli retain original hashes. Fresh large Rocksdict 0.3.28 outputs use exactly the published generator but are not byte-identical to the original fixtures. Two fresh copies differ by 24 tail bytes each at identical file lengths. Keep fresh hashes and do not pool timings across this boundary.

[MA1127](../MA1127/receipt_test.go) calibrates genuine manifest-backed Concat competition on the new pin. Signed ranges must populate actual verified root entries without fallback, not inject mock charges. Use the existing FIFO and identical caps in the subsequent mixed comparison; independently report root, wrapper and projected recipe charges below and above ~315 KiB of prior headroom. Nothing has been changed on production or research branches.
