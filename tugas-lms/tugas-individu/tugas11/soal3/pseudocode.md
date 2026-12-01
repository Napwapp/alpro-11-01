```text
type tabInt : array [0..127] of integer

procedure isiArray(in/out A : tabInt, in n : integer)
{I.S. terdefinisi n (n <= 128)
 F.S. A berisi n bilangan dari masukan}

kamus
    i : integer
algoritma
    for i <- 0 to n-1 do
        input(A[i])
    endfor
endprocedure

procedure balik(in/out A : tabInt, in n : integer)
{I.S. terdefinisi array A berisi n bilangan
 F.S. isi A terbalik}

kamus
    i, tmp : integer
algoritma
    for i <- 0 to (n div 2) - 1 do
        tmp <- A[i]
        A[i] <- A[n-1-i]
        A[n-1-i] <- tmp
    endfor
endprocedure

function isZigzag(A : tabInt, n : integer) -> boolean
{mengembalikan true jika elemen A berselang-seling naik-turun}

kamus
    ok : boolean
    i : integer
algoritma
    ok <- true
    if n >= 2 then
        if A[0] = A[1] then
            ok <- false
        endif
    endif
    i <- 1
    while ok and i <= n-2 do
        if not ((A[i] > A[i-1] and A[i] > A[i+1]) or
                (A[i] < A[i-1] and A[i] < A[i+1])) then
            ok <- false
        endif
        i <- i + 1
    endwhile
    return ok
endfunction

procedure cetak(in A : tabInt, in n : integer)
kamus
    i : integer
algoritma
    for i <- 0 to n-1 do
        output(A[i])
    endfor
endprocedure

program UjiZigzag
kamus
    data : tabInt
    n : integer
algoritma
    input(n)
    isiArray(data, n)
    output(isZigzag(data, n))
    balik(data, n)
    cetak(data, n)
    output(isZigzag(data, n))
endprogram
```