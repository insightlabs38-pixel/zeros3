import unittest
from analyze import metrics

class RangeTest(unittest.TestCase):
    def test_rounding_time_and_identity(self):
        r=[(0,"a",32768,0,9,0), (1,"a",32768,9,10,0),
           (2,"a",32768,0,9,0), (3,"a",32768,16384,16390,0),
           (4,"a",32769,0,9,0), (5,"a",32768,0,9,1),
           (300,"a",32768,0,9,0), (302,"a",32768,-1,-1,0),
           (1000,"a",32768,3,32768,0)]
        q=metrics(r,True,4096)
        self.assertEqual(q["population"]["evaluated"],6)
        self.assertEqual(q["population"]["invalid"],1)
        self.assertEqual(q["population"]["whole"],1)
        self.assertEqual(q["repeated_by_gap_ms"][1], {
            "same_object":3,"exact_span":0,"same_rounded_span":2,"page_overlap":2})
        self.assertEqual(q["repeated_by_gap_ms"][20], {
            "same_object":3,"exact_span":1,"same_rounded_span":2,"page_overlap":2})
        self.assertEqual(q["repeated_by_gap_ms"][1000]["exact_span"],2)
        self.assertEqual(metrics(r,False,4096)["repeated_by_gap_ms"][20]["exact_span"],2)

if __name__=="__main__": unittest.main()
