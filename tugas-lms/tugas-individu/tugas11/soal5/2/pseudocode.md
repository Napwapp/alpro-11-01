```text
program TokoBuku
kamus
    T : tabBuku
    N, i : integer
    X : string
algoritma
    N <- 0
    for i <- 1 to 10 do
        tambahBuku(T, N)
    endfor
    input(X)
    cetak(T, N, X)
endprogram
```