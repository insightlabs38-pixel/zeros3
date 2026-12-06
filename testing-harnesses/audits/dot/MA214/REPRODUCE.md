# Reproduce MA214
Restore selected MA211 and apply patches/selected.patch with zero fuzz for
the selected engine. Build root historical tests and validate the existing
LIST/XML and namespace paths; see LR140 exact-source qualification.
For the experimental panels, apply code/lab.patch to MA211 and compile
code/list_test.go.txt alongside root store_test.go. It exposes the
seven-way crossover; code/run.sh and scheme.sh run the same native LR140
checkpoint and overlay fixtures. The matching older five-way and
same-page controls can be reconstructed using geometry.py, restart.py and
same.py in order on the LR140 work tree. The patches do not affect
the publication branch's historical root. Derive the additional
pure restart-policy preview via native_restart.py applied on the selected
iterator source and run focused wire/race qualification separately.
Concatenate qualification.tar.gz.part-* in lexical order to extract
the page, restart, same-page and concurrent receipts.
