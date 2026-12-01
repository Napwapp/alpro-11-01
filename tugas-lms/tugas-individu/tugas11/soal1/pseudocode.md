```text
program TitikTengah
kamus
    type titik < x, y : real >
    P1, P2, M : titik
algoritma
    input(P1.x, P1.y, P2.x, P2.y)
    M <- tengah(P1, P2)
    output(M.x, M.y)
endprogram

function tengah(P1, P2 : titik) -> titik
{diterima nilai sumbu dari titik P1 dan P2, untuk mengembalikan
 titik tengah dari P1 dan P2}
kamus
    T : titik
algoritma
    T.x <- (P1.x + P2.x) / 2
    T.y <- (P1.y + P2.y) / 2
    return T
endfunction
```