
package kendaraan

import "fmt"

// Struct Mobil menggunakan embedding Kendaraan
type Mobil struct {
	Kendaraan
	jumlahPintu int
}

// Constructor untuk membuat mobil
func NewMobil(
	id, nama string,
	hargaSewa int,
	jumlahPintu int,
) (*Mobil, error) {

	k, err := NewKendaraan(id, nama, "Mobil", hargaSewa)
	if err != nil {
		return nil, err
	}

	if jumlahPintu < 2 {
		return nil, fmt.Errorf("jumlah pintu minimal 2")
	}

	return &Mobil{
		Kendaraan:   *k,
		jumlahPintu: jumlahPintu,
	}, nil
}

// Method khusus untuk Mobil
func (m *Mobil) Label() string {
	return fmt.Sprintf("%s (%d pintu)", m.Nama(), m.jumlahPintu)
}
