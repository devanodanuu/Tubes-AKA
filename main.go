package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strings"
)

// loadUniqueClubs membaca file CSV FIFA dan mengekstrak daftar klub unik
func loadUniqueClubs(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("file CSV kosong")
	}

	// Mencari indeks kolom "Club" secara dinamis dari baris header
	clubIdx := -1
	for i, col := range records[0] {
		if strings.TrimSpace(col) == "Club" {
			clubIdx = i
			break
		}
	}
	if clubIdx == -1 {
		return nil, fmt.Errorf("kolom 'Club' tidak ditemukan")
	}

	// Deduplikasi nama klub menggunakan map
	seenClubs := make(map[string]bool)
	var clubs []string

	for _, row := range records[1:] {
		if len(row) > clubIdx {
			club := strings.TrimSpace(row[clubIdx])
			if club != "" && club != "No Club" && !seenClubs[club] {
				seenClubs[club] = true
				clubs = append(clubs, club)
			}
		}
	}

	return clubs, nil
}

func main() {
	clubs, err := loadUniqueClubs("FIFA23_official_data.csv")
	if err != nil {
		log.Fatalf("Gagal memuat dataset: %v", err)
	}

	fmt.Printf("Total klub unik berhasil dimuat: %d klub\n", len(clubs))
	fmt.Println("Sampel 10 tim pertama:", clubs[:10])
}
