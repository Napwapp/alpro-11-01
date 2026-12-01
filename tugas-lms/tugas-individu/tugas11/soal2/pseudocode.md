```text
type geoCircle < area, circumference : real >
type circle <
    radius : real
    color : string
    property : geoCircle
>

procedure isiData(in/out lingkaran : circle)
{I.S. data lingkaran telah siap pada piranti masukan (radius dan color)
 F.S. radius dan color dari lingkaran telah terisi dari masukan}
 
algoritma
    input(lingkaran.radius, lingkaran.color)
endprocedure

procedure hitung(in/out lingkaran : circle)
{I.S. terdefinisi data lingkaran (radius dan color)
 F.S. area dan circumference berisi luas dan keliling lingkaran}
algoritma
    lingkaran.property.area <- 3.14 * lingkaran.radius * lingkaran.radius
    lingkaran.property.circumference <- 2 * 3.14 * lingkaran.radius
endprocedure

program Lingkaran
kamus
    lk : circle
algoritma
    isiData(lk)
    hitung(lk)
    output(lk.property.area, lk.property.circumference)
endprogram
```