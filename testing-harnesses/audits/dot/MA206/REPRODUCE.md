Restore the exact MA205 DF45 source and apply the preview in a scratch module.
Use the native DF45 test suite and add the inventory tests from code/.
The four independent phase patches are based on MA205 without regenerating
the table; the final preview includes exactly the official regenerated table.
Set MA206_ROOT to ext4 scratch for the isolated scan. Run the key/path test
against stock, keypath, scan and combined; run scan at MA206_N=2048 and
16384. For native tests set ZEROS3_PLAN_CACHE=256 and set MA206_N to
256 or 4096 for warm, or 4096/16384 for cold. Rotate stock, preview and a
byte-identical stock alias; compare both per-pass allocations and exact plans.
