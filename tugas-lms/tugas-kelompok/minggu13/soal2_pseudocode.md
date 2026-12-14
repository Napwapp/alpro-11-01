```text
kamus
  constant NMAX : integer = 100
  type tabInt : array [0..NMAX-1] of integer

function cariSeq(T: tabInt, n, x: integer) -> integer
  kamus
    i : integer
  algoritma
    i <- 0
    for i < n do
      if T[i] = x then
        return i
      endif
      i <- i + 1
    endfor
    return -1
endfunction

procedure irisan(in A, B: tabInt, in nA, nB: integer, in/out H: tabInt, in/out nH: integer)
  kamus
    i : integer
  algoritma
    nH <- 0
    for i <- 0 to nA - 1 do
      if cariSeq(B, nB, A[i]) <> -1 then
        H[nH] <- A[i]
        nH <- nH + 1
      endif
    endfor
endprocedure

program irisanHimpunan
  kamus
    A, B, H : tabInt
    nA, nB, nH, i : integer
  algoritma
    input(nA)
    for i <- 0 to nA - 1 do
      input(A[i])
    endfor

    input(nB)
    for i <- 0 to nB - 1 do
      input(B[i])
    endfor

    irisan(A, B, nA, nB, H, nH)

    if nH = 0 then
      print("Irisan kosong")
    else
      for i <- 0 to nH - 1 do
        print(H[i])
      endfor
    endif
endprogram
```