package bangun

import "math"

// Persegi
func Persegi(sisi float64) (luas, keliling float64) {
	luas = sisi * sisi
	keliling = 4 * sisi
	return
}

// Persegi Panjang
func PersegiPanjang(panjang, lebar float64) (luas, keliling float64) {
	luas = panjang * lebar
	keliling = 2 * (panjang + lebar)
	return
}

// Segitiga
func Segitiga(alas, tinggi, sisiA, sisiB, sisiC float64) (luas, keliling float64) {
	luas = 0.5 * alas * tinggi
	keliling = sisiA + sisiB + sisiC
	return
}

// Lingkaran
func Lingkaran(jari float64) (luas, keliling float64) {
	luas = math.Pi * jari * jari
	keliling = 2 * math.Pi * jari
	return
}
