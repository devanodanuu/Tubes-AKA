package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var uniqueEntities []string

type AlgoMetrics struct {
	Executed        bool  `json:"executed"`
	TimeNs          int64 `json:"time_ns"`
	BasicOperations int64 `json:"basic_operations"`
}

type CalculationResponse struct {
	N                   int64       `json:"n"`
	TeamsSample         []string    `json:"teams_sample"`
	TotalTeamsDisplayed int64       `json:"total_teams_displayed"`
	DigitCount          int         `json:"digit_count"`
	ResultPreview       string      `json:"result_preview"`
	Iterative           AlgoMetrics `json:"iterative"`
	Recursive           AlgoMetrics `json:"recursive"`
}

// Memuat klub unik + cadangan nama pemain agar mendukung uji skala besar hingga n = 10.000
func loadFIFAData(filePath string) ([]string, int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, 0, err
	}
	if len(records) < 2 {
		return nil, 0, fmt.Errorf("file CSV kosong atau tidak memiliki data")
	}

	clubIdx, nameIdx := -1, -1
	for i, col := range records[0] {
		cleanCol := strings.TrimSpace(col)
		if cleanCol == "Club" {
			clubIdx = i
		} else if cleanCol == "Name" {
			nameIdx = i
		}
	}
	if clubIdx == -1 {
		return nil, 0, fmt.Errorf("kolom 'Club' tidak ditemukan pada header CSV")
	}

	seenClubs := make(map[string]bool)
	seenPlayers := make(map[string]bool)
	var clubs, players []string

	for _, row := range records[1:] {
		if len(row) > clubIdx {
			club := strings.TrimSpace(row[clubIdx])
			if club != "" && club != "No Club" && !seenClubs[club] {
				seenClubs[club] = true
				clubs = append(clubs, club)
			}
		}
		if nameIdx != -1 && len(row) > nameIdx {
			player := strings.TrimSpace(row[nameIdx])
			if player != "" && !seenPlayers[player] {
				seenPlayers[player] = true
				players = append(players, player+" (All-Star XI)")
			}
		}
	}

	clubCount := len(clubs)
	allEntities := append(clubs, players...)
	return allEntities, clubCount, nil
}

func factorialIterative(n int64) *big.Int {
	result := big.NewInt(1)
	for i := int64(1); i <= n; i++ {
		result.Mul(result, big.NewInt(i))
	}
	return result
}

func factorialRecursive(n int64) *big.Int {
	if n == 0 {
		return big.NewInt(1)
	}
	temp := big.NewInt(n)
	return temp.Mul(temp, factorialRecursive(n-1))
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	nStr := r.URL.Query().Get("n")
	method := r.URL.Query().Get("method")
	if method == "" {
		method = "both"
	}

	n, err := strconv.ParseInt(nStr, 10, 64)
	if err != nil || n < 0 || n > 10000 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Parameter 'n' harus bilangan bulat antara 0 hingga 10000",
		})
		return
	}

	var iterMetrics, recMetrics AlgoMetrics
	var finalResult *big.Int

	runs := int64(1)
	if rStr := r.URL.Query().Get("runs"); rStr != "" {
		if parsedRuns, err := strconv.ParseInt(rStr, 10, 64); err == nil && parsedRuns >= 1 && parsedRuns <= 100 {
			runs = parsedRuns
		}
	}

	if method == "iterative" || method == "both" {
		_ = factorialIterative(n) // 1x warm-up di luar timer
		start := time.Now()
		var res *big.Int
		for r := int64(0); r < runs; r++ {
			res = factorialIterative(n)
		}
		elapsed := time.Since(start).Nanoseconds() / runs
		iterMetrics = AlgoMetrics{Executed: true, TimeNs: elapsed, BasicOperations: n}
		finalResult = res
	}

	if method == "recursive" || method == "both" {
		_ = factorialRecursive(n) // 1x warm-up di luar timer
		start := time.Now()
		var res *big.Int
		for r := int64(0); r < runs; r++ {
			res = factorialRecursive(n)
		}
		elapsed := time.Since(start).Nanoseconds() / runs
		recMetrics = AlgoMetrics{Executed: true, TimeNs: elapsed, BasicOperations: n}
		finalResult = res
	}

	if finalResult == nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Parameter 'method' harus 'iterative', 'recursive', atau 'both'",
		})
		return
	}

	resStr := finalResult.String()
	digitCount := len(resStr)
	preview := resStr
	if digitCount > 30 {
		preview = fmt.Sprintf("%s...%s", resStr[:15], resStr[digitCount-15:])
	}

	sampleLimit := int(n)
	if sampleLimit > 15 {
		sampleLimit = 15
	}
	if sampleLimit > len(uniqueEntities) {
		sampleLimit = len(uniqueEntities)
	}

	resp := CalculationResponse{
		N:                   n,
		TeamsSample:         uniqueEntities[:sampleLimit],
		TotalTeamsDisplayed: n,
		DigitCount:          digitCount,
		ResultPreview:       preview,
		Iterative:           iterMetrics,
		Recursive:           recMetrics,
	}

	json.NewEncoder(w).Encode(resp)
}

func main() {
	var clubCount int
	var err error
	uniqueEntities, clubCount, err = loadFIFAData("FIFA23_official_data.csv")
	if err != nil {
		log.Fatalf("Gagal memuat CSV: %v", err)
	}

	fmt.Printf("Berhasil memuat %d klub unik (total %d entitas siap uji).\n", clubCount, len(uniqueEntities))

	http.HandleFunc("/api/calculate", calculateHandler)
	http.Handle("/", http.FileServer(http.Dir("./web")))

	fmt.Println("Server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
