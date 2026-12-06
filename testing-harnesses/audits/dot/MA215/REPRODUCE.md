# Reproduce MA215
Restore selected MA214 (../RECENT_DF45.md); check patches/selected.patch
with zero fuzz for the exact token-only engine. Build Go 1.27. Use the
root native tests for public test signer helpers; never enter real
credentials. For the full signed materialization probe use
code/materialization-lab.patch and signed_list_test.go.txt. Run in
scratch with the two LR140 fixture roots and code/run.sh. The test runs
pre-signed local requests directly through the handler and checks the
full XML body before/after, without sockets or a remote server.
For cursor curves use code/token.py on a separate token tree of the
materialization lab, plus the cursor parity and endpoint tests. The
production-token generator under code/exact_token.py applies to the
selected MA214 engine, not a lab source.
Concatenate qualification.tar.gz.part-* in lexical order before extraction.
