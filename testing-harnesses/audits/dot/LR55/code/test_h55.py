import argparse,pathlib,random,tempfile,unittest
from h55 import (Fs, Read, make, PAGED, RAW, RAWPOINT, Z3, Z9, DICT, FRONT, SHARED, FSST, FSSTPOINT, ADAPT, DICTZ, FRONTZ)

parser=argparse.ArgumentParser()
parser.add_argument('--lib',type=pathlib.Path)
args,remainder=parser.parse_known_args()
fs=Fs(args.lib) if args.lib else None
class T(unittest.TestCase):
    def test_same_records(self):
        rng=random.Random(552)
        xs=[b'\0'*i+b'\xff'+rng.randbytes((i%19)+1) for i in range(53)]
        xs+=list(reversed(xs))+[b'\0\0\x01']*57
        modes=[RAW,RAWPOINT,Z3,Z9,DICT,FRONT,SHARED,ADAPT,DICTZ,FRONTZ,*PAGED]
        if fs:modes += [FSST,FSSTPOINT]
        with tempfile.TemporaryDirectory() as d:
            p=pathlib.Path(d)/'h'
            for g in (1,2,9,16,64,256):
                for m in modes:
                    make(p,xs,g,m,fs)
                    r=Read(p,fs);self.assertEqual(r.measure,m)
                    try:
                        for j in (0,len(xs)-1,1,2,14,50,104):self.assertEqual(xs[j],r.get(j,False))
                        for k in range(r.num):self.assertEqual(xs[k*g:(k+1)*g],r.block(k,True))
                    finally:r.term()
    def test_incomplete_local_write(self):
        with tempfile.TemporaryDirectory() as d:
            p=pathlib.Path(d)/'h'
            make(p,[b'abc',b'01234'],2,Z3)
            data=p.read_bytes()
            p.write_bytes(data[:-1])
            try:
                Read(p,None)
            except ValueError:
                return
            self.fail('incomplete frame accepted')
if __name__=='__main__':unittest.main(argv=['test_h55.py',*remainder])
