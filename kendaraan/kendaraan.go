package kendaraan

import (
	"fmt"
	"strings"
)

// Struct dasar kendaraan
type Kendaraan struct {
	id        string
	nama      string
	jenis     string
	hargaSewa int
	tersedia  bool
}

// Constructor untuk membuat kendaraan
func NewKendaraan(id, nama, jenis string, hargaSewa int) (*Kendaraan, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("ID kendaraan tidak boleh kosong")
	}

	if strings.TrimSpace(nama) == "" {
		return nil, fmt.Errorf("nama kendaraan tidak boleh kosong")
	}

	if strings.TrimSpace(jenis) == "" {
		return nil, fmt.Errorf("jenis kendaraan tidak boleh kosong")
	}

	if hargaSewa <= 0 {
		return nil, fmt.Errorf("harga sewa harus lebih dari 0")
	}

	return &Kendaraan{
		id:        id,
		nama:      nama,
		jenis:     jenis,
		hargaSewa: hargaSewa,
		tersedia:  true,
	}, nil
}

// Method untuk mendapatkan nama kendaraan
func (k *Kendaraan) Nama() string {
	return k.nama
}

// Method untuk mendapatkan harga sewa
func (k *Kendaraan) HargaSewa() int {
	return k.hargaSewa
}

// Method untuk mendapatkan status ketersediaan
func (k *Kendaraan) Tersedia() bool {
	return k.tersedia
}

// Method untuk menampilkan informasi kendaraan
func (k *Kendaraan) Info() string {
	return fmt.Sprintf(
		"%s | Jenis: %s | Harga Sewa: Rp%d",
		k.Label(),
		k.jenis,
		k.hargaSewa,
	)
}

func (k *Kendaraan) Label() string {
	return k.nama
}