# DF251 ideas (beyond the mission)
- A measurement that learns: auto already sees, for every question, whether the answer changed when it was asked wider. Kept as a histogram beside the report,
  this would be the recall of the application's own questions, without a true answer ever being computed.
- Re-embedding with a new model is a new dimension, so a new field. Two fields and two indexes in one collection work today; what lacks is a question that is asked of both while
  rows move over, with distances that cannot be compared: ranks could be.
- A stage is a fork that only one client writes. Several clients that each load a range of keys need several stages and one decision that takes them all (transactions bring one).
