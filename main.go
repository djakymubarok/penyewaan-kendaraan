package main

import (
	"fmt"
	"praktikum/kendaraan"
)

func main() {
	fmt.Println("=== SISTEM PENYEWAAN KENDARAAN ===")

	// Membuat mobil
	mobil, err := kendaraan.NewMobil(
		"M001",
		"Mclaren 720s",
		30000000,
		2,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Membuat motor
	motor, err := kendaraan.NewMotor(
		"MT001",
		"Honda CBR 1000RR",
		5000000,
		1000,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("\n=== DATA MOBIL ===")
	fmt.Println("Label:", mobil.Label())
	fmt.Println("Info:", mobil.Info())

	fmt.Println("\n=== DATA MOTOR ===")
	fmt.Println("Label:", motor.Label())
	fmt.Println("Info:", motor.Info())

	// Menguji embedding
	fmt.Println("\n=== CETAK INFORMASI ===")
	cetakInfoKendaraan(&mobil.Kendaraan)
}

// Fungsi untuk menerima pointer Kendaraan
func cetakInfoKendaraan(k *kendaraan.Kendaraan) {
	fmt.Println("Informasi kendaraan:", k.Info())
}
