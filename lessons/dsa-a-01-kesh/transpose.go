// Package dsa — DSA-A.01: LeetCode 867 (Transpose Matrix) va kesh.
//
// Videodagi kod: kvadrat jadvalni ikki tartibda aylantirish (qatorlab, ustunlab)
// va vazifa uchun boʻsh transpose, transposeBlok (TASK.md).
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

// transpose: LeetCode 867. m×n jadvaldan yangi n×m jadval qaytaradi.
// VAZIFA (TASK.md 1): istalgan m×n uchun yozing; kiruvchi jadvalni oʻzgartirmang.
func transpose(matrix [][]int) [][]int {
	return nil
}

// transposeBlok: xuddi shu natija, jadvalni b×b bloklarga boʻlib.
// VAZIFA (TASK.md 2, ixtiyoriy): yozmasangiz, tekshiruv SKIP.
func transposeBlok(matrix [][]int, b int) [][]int {
	return nil
}
