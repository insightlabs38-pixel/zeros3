from fractions import Fraction as F
N=1<<20;groups=(N+63)//64
print("occupancy,stock_bytes,six_byte_slots,rank_bytes,rank_vs_stock,construction_with_stock")
for fill in (F(1,20), F(1,4), F(1,2), F(3,5), F(2,3), F(3,4)):
    n=int(N*fill)
    dense=8*n+12*groups
    print(f'{float(fill):.3f},{8*N},{6*N+2},{dense},{dense/(8*N):.4f},{dense+8*N}')
