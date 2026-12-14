# MA2876 — Full native reopen with bounded run metadata memory

MA2874's synchronous buffered borrow reduced natural run-open
allocation 42.2% and CPU 18.5%, but that isolated measurement
does not bound full startup. Route only the existing persisted-run
open call through equivalent metadata decoders. Compare unchanged
fence, exact pack table reserve, borrow alone, and their combination
on the natural 1.114M-row default-threshold fixture. Require identical
physical pack tree, deep verify, and signed read output. This is a
diagnostic; do not combine with the workers or MA2875 allocation patch.
