- Compare capped geometric scratch and exact-size vs one-lookahead reads
  before unifying loose scratch with other CAS consumers.
- Keep ownership local to the reader that copies previous bytes before
  another read. Do not lend buffers to served cache or ordinary GET.
- Study small single-part uploads separately; large assembly results do
  not imply the same overhead tradeoff when there is no reuse opportunity.
