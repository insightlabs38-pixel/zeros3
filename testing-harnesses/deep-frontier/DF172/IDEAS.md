# Beyond DF172
- **Compose from retired sources.** A view of an object whose chunks were retired onto a delta stores its bytes again. The result could be committed as a reference to ranges of the source's
  body from the start, which needs a body kind with ranges of another object and a rule for its lifetime.
- **Align without a rewrite.** Declared cuts could come with the upload (a header naming a catalog object), so that no chunk is written twice.
