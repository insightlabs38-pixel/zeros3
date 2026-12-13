import unittest
from placement import experiment

class PlacementTests(unittest.TestCase):
    def test_expiry_reclaim_and_resurrection(self):
        sizes = [5,5,5]
        a = [(0,0,1,[0,0,1]), (1,0,1,[2]), (2,0,4,[0])]
        # Initial writes count each physically absent digest, not each ref.
        r = experiment(sizes,a,10,10,10,"fifo",1)
        self.assertEqual(r[:5], (20,0,10,10,5))
        self.assertEqual(r[-2:], (1,1))

    def test_overlap_pins_shared_record(self):
        sizes = [5,5,5]
        a = [(0,0,1,[0,1]),(1,2,4,[1,2])]
        r = experiment(sizes,a,10,0,10,"fixed",2)
        self.assertEqual(r[0],15)
        self.assertEqual(r[4],10)
        self.assertEqual(r[1:3],(0,0))
        self.assertEqual(r[-2:],(2,2))

    def test_limiting_open_heads_does_not_drop_records(self):
        sizes = [6]*4
        a = [(0,0,5,[0]),(0,2,5,[1]),(1,0,5,[2]),(1,2,5,[3])]
        for policy in ("fifo","fixed","online","oracle"):
            r=experiment(sizes,a,12,0,12,policy,3)
            self.assertEqual(r[3:5],(24,24))
            self.assertLessEqual(r[6],12)

if __name__=="__main__":
    unittest.main()
