# MA2847: actual inventory reload holdout for unchanged-row word loads

MA2845's raw direct-locator CPU helped, but the changed decoder did
not consistently speed the parsing phase or the compressed controls.
Before considering the patch, use the exact same physical raw V2
files and full inventory-reload procedure as MA2833. Counterbalance
stock, a same-binary identical-path placebo, and word decoding. Keep
real file identity, deep verification, signed ranges and exact data
unchanged. Treat a speed difference inside placebo noise as a hold.
