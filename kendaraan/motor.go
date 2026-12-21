package kendaraan

import "fmt"

// Struct Motor menggunakan embedding Kendaraan
type Motor struct {
	kendaraan   Kendaraan
	kapasitasCC int
}

// Constructor untuk membuat motor
func NewMotor(
	id, nama string,
	hargaSewa int,
	kapasitasCC int,
) (*Motor, error) {

	k, err := NewKendaraan(id, nama, "Motor", hargaSewa)
	if err != nil {
		return nil, err
	}

	if kapasitasCC <= 0 {
		return nil, fmt.Errorf("kapasitas mesin harus lebih dari 0")
	}

	return &Motor{
		kendaraan:   *k,
		kapasitasCC: kapasitasCC,
	}, nil
}

// Method khusus untuk Motor
func (m *Motor) Label() string {
	return fmt.Sprintf(
		"%s (%d CC)",
		m.kendaraan.Nama(),
		m.kapasitasCC,
	)
}

func (m *Motor) Info() string {
	return m.kendaraan.Info()
}
func (m *Motor) Nama() string {
	return m.kendaraan.Nama()
}

func (m *Motor) HargaSewa() int {
	return m.kendaraan.HargaSewa()
}

func (m *Motor) Tersedia() bool {
	return m.kendaraan.Tersedia()
}
