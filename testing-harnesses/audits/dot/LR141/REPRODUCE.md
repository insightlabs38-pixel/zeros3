# Reproduce LR141
Restore the MA214 selected overlay. Use code/lab.patch for the first
fixed/adaptive slot panel and code/ownership-lab.patch for the independent
>=64 requested-key guard and ownership probe. Build Go 1.27 with
root store_test.go and one listed lab test file renamed *_test.go;
the first code/run.sh expects lr141.test. Use existing LR140 exact
checkpoint and edited overlay fixtures on ext4. For the wider pilot,
run with GOMAXPROCS=4 for sizes 16,64,128,1000. Keep live values for a
page through other calls and Close via TestLR141ResultOwnership.
Exact production-shape preview removes lab switches. Apply the patch
on the MA214 selected base with zero fuzz in isolated scratch.
