package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"
)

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

// Algoritma Faktorial Iteratif: Kompleksitas Waktu O(n), Ruang Tambahan O(1)
func factorialIterative(n int64) *big.Int {
	result := big.NewInt(1)
	for i := int64(1); i <= n; i++ {
		result.Mul(result, big.NewInt(i))
	}
	return result
}

// Algoritma Faktorial Rekursif: Kompleksitas Waktu O(n), Ruang Call-Stack O(n)
func factorialRecursive(n int64) *big.Int {
	if n == 0 {
		return big.NewInt(1)
	}
	temp := big.NewInt(n)
	return temp.Mul(temp, factorialRecursive(n-1))
}

func main() {
	clubs, err := loadUniqueClubs("FIFA23_official_data.csv")
	if err != nil {
		log.Fatalf("Gagal memuat dataset: %v", err)
	}
	fmt.Printf("Dataset siap (%d klub unik).\n\n", len(clubs))

	// Uji coba benchmarking CLI pada beberapa variasi ukuran input n
	testInputs := []int64{10, 50, 100, 500}
	for _, n := range testInputs {
		startIter := time.Now()
		resIter := factorialIterative(n)
		durIter := time.Since(startIter).Nanoseconds()

		startRec := time.Now()
		resRec := factorialRecursive(n)
		durRec := time.Since(startRec).Nanoseconds()

		// Konversi ke string dilakukan DI LUAR timer
		resStr := resIter.String()
		if resStr != resRec.String() {
			log.Fatalf("Hasil tidak konsisten pada n=%d", n)
		}

		fmt.Printf("n = %-4d | Digit: %-5d | Iteratif: %-8d ns | Rekursif: %-8d ns\n",
			n, len(resStr), durIter, durRec)
	}
}
