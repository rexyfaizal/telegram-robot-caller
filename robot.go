package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// callRobot menangani logika penentuan ID, Rute (dd0/ddc), dan penembakan API Flask
func callRobot(robotName string, subAreaTarget string) error {
	// 1. Bersihkan input nama robot
	nama := strings.TrimSpace(strings.ToUpper(robotName))

	// 2. Database Logika Robot
	robots := map[string]string{
		"GRAVON": "B6824122044509M",
		"STRATO": "B6824122044619X",
		"REXEL":  "B682406903504Uw",
		"BRONTO": "B6824122044239l",
		"RUGO":   "B6824122044469I",
	}

	// Ambil ID Robot dari map
	robotID, exists := robots[nama]
	if !exists {
		return fmt.Errorf("robot dengan nama '%s' tidak terdaftar di database", nama)
	}

	// 3. Tentukan Jalur (Route) menggunakan Tagged Switch
	var route string
	switch nama {
	case "GRAVON", "STRATO":
		route = "dd0"
	case "REXEL", "BRONTO", "RUGO":
		route = "ddc"
	default:
		return fmt.Errorf("jalur rute untuk robot '%s' tidak diketahui", nama)
	}

	// 4. Gabungkan Rute dan Tujuan Langsung (Tanpa Swap)
	tujuanText := strings.TrimSpace(subAreaTarget)
	routeTujuan := route + tujuanText

	// 5. Pembentukan URL Flask Akhir
	// ✅ URL Baru: Disamakan dengan n8n menggunakan ?robotId=
	urlTarget := fmt.Sprintf("http://10.5.0.107:5000/startrobot/poi%s?robotId=%s", routeTujuan, robotID)

	// Debugging log untuk melihat URL di terminal
	log.Printf("[HTTP] Menembak endpoint robot: %s", urlTarget)

	// 6. Eksekusi Request HTTP GET dengan Timeout 10 Detik
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(urlTarget)
	if err != nil {
		return fmt.Errorf("gagal menghubungi Flask: %w", err)
	}
	defer resp.Body.Close()

	// Jika Flask merespons selain status OK (200), anggap gagal
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("flask merespons dengan status error: %s", resp.Status)
	}

	return nil
}
