# Beyond DF173
1. A table record can give one column without the others: a projection of a CSV or a log (DF172's views) could read a third of a record's work and none of its text.
2. ULog, pcap and other files of tagged messages need their messages sorted by kind before rows show (F54 measured -30% on ULog): a container codec, not a record codec.
