```text
type tabNilai : array [1..100] of integer

procedure inputData(in/out t : tabNilai, in/out n : integer)
{I.S. data nilai suatu kelas telah siap pada piranti masukan
 F.S. t berisi n data nilai, pembacaan berhenti saat masukan negatif}

kamus
    x : integer
algoritma
    n <- 0
    input(x)
    while x >= 0 and n < 100 do
        n <- n + 1
        t[n] <- x
        input(x)
    endwhile
endprocedure

function tertinggi(t : tabNilai, n : integer) -> integer
{diberikan array t berisi n data nilai, mengembalikan nilai tertinggi}

kamus
    i, maks : integer
algoritma
    maks <- t[1]
    for i <- 2 to n do
        if t[i] > maks then
            maks <- t[i]
        endif
    endfor
    return maks
endfunction

program NilaiUjian
{menyimpan data nilai 2 kelas, menampilkan nilai tertinggi tiap kelas}

kamus
    kelasA, kelasB : tabNilai
    nA, nB : integer
algoritma
    inputData(kelasA, nA)
    inputData(kelasB, nB)
    output(tertinggi(kelasA, nA))
    output(tertinggi(kelasB, nB))
endprogram
```