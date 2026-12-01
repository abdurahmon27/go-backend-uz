// Package dsa — DSA-A.01: LeetCode 867 (Transpose Matrix) va kesh. YECHIM (TASK.md).
package dsa

// nusxa: m'ni t'ga xuddi oʻzidek koʻchiradi (t[i][j] = m[i][j]): ikkala jadval ham
// qator boʻylab ketma-ket. Transpose bilan solishtirish uchun asos.
func nusxa(m, t [][]int) {
	for i := range m {
		for j := range m[i] {
			t[i][j] = m[i][j]
		}
	}
}

// qatorlab: m'ni t'ga aylantiradi (t[j][i] = m[i][j]). Ichki sikl j:
// m qator boʻylab ketma-ket oʻqiladi, t ustun boʻylab yoziladi. Faqat n×n uchun.
func qatorlab(m, t [][]int) {
	for i := range m {
		for j := range m[i] {
			t[j][i] = m[i][j]
		}
	}
}

// ustunlab: xuddi shu natija, lekin ichki sikl i:
// m ustun boʻylab oʻqiladi, t qator boʻylab ketma-ket yoziladi. Faqat n×n uchun.
func ustunlab(m, t [][]int) {
	for j := range m {
		for i := range m {
			t[j][i] = m[i][j]
		}
	}
}

// yangi: rows×cols oʻlchamli yangi jadval, har qator oʻz make'i bilan.
func yangi(rows, cols int) [][]int {
	t := make([][]int, rows)
	for i := range t {
		t[i] = make([]int, cols)
	}
	return t
}

// transpose: LeetCode 867. m×n jadvaldan yangi n×m jadval qaytaradi.
// Natijada qatorlar soni = kiruvchining ustunlar soni. Kiruvchi jadval oʻzgarmaydi.
func transpose(matrix [][]int) [][]int {
	m, n := len(matrix), len(matrix[0])
	t := yangi(n, m)
	for i := range m {
		for j := range n {
			t[j][i] = matrix[i][j]
		}
	}
	return t
}

// transposeBlok: xuddi shu natija, jadvalni b×b bloklarga boʻlib.
func transposeBlok(matrix [][]int, b int) [][]int {
	t := yangi(len(matrix[0]), len(matrix))
	blokla(matrix, t, b)
	return t
}

// blokla: m'ni t'ga b×b bloklab aylantiradi. Bitta blok ichida m'ning b qatori va
// t'ning b qatori ishlatiladi: b ni kichik tanlasak, ikkala tomon ham keshda qoladi.
// Chetdagi bloklar kichikroq boʻladi (min).
func blokla(m, t [][]int, b int) {
	rows, cols := len(m), len(m[0])
	for i0 := 0; i0 < rows; i0 += b {
		for j0 := 0; j0 < cols; j0 += b {
			for i := i0; i < min(i0+b, rows); i++ {
				for j := j0; j < min(j0+b, cols); j++ {
					t[j][i] = m[i][j]
				}
			}
		}
	}
}
