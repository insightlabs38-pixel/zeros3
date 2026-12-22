# DF126 state

- Status: DF126_READY. Contributor slot 1 of group DF126/DF127. The integrator DF127 merges, qualifies and publishes.
- Owner token df126-f216fee48763: lease released, renewal stopped. This branch stays as it is for DF127.
- Baseline pin: research/next acf2bf82de896654b4f975ba9620f85de9106e7e, engine blob ced17be5eee2e8db7f1da671a506590c6a7598ba.
- Candidate engine blob (zeros3.go): 0c6ad5a3ca59d920fd03c351ab5f4a94be6b1df7. The wide suites ran on commit a170c26b; since then only
  the section index in the header comment of zeros3.go changed. The focused DF126/37/45/125 tests were repeated on this tree
  in both modes.
- Not run, by contract: validate.sh fast and authority, or any other blanket gate. DF127 qualifies the combined tree.
- Remaining for DF127: regenerate the section index and producer sums on the combined tree, then the gates.
- Nothing pending here. Open questions with evidence are under "Checked and not changed" in README.md; further work is in IDEAS.md.
