package main

import (
	"fmt"
	"math"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Menu Utama Kategori Tempat
func SendKategoriMenu(bot *tgbotapi.BotAPI, chatID int64, messageID int, robotName string) {
	editText := fmt.Sprintf("Robot %s dipilih.\nPilih Kelompok / Departemen:", robotName)
	editMsg := tgbotapi.NewEditMessageText(chatID, messageID, editText)
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏭 GUDANG", fmt.Sprintf("kat_%s|GUDANG|page=1", robotName)),
			tgbotapi.NewInlineKeyboardButtonData("📦 BUFFER", fmt.Sprintf("kat_%s|BUFFER|page=1", robotName)),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✂️ CUTTING", fmt.Sprintf("kat_%s|CUTTING|page=1", robotName)),
			tgbotapi.NewInlineKeyboardButtonData("🧵 LINE", fmt.Sprintf("kat_%s|LINE|page=1", robotName)),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⚡ CHARGER", fmt.Sprintf("kat_%s|CHARGER|page=1", robotName)),
			tgbotapi.NewInlineKeyboardButtonData("🚪 RUANGAN", fmt.Sprintf("kat_%s|RUANGAN|page=1", robotName)),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⬅️ Kembali ke Pilihan Robot", "back_robot"),
		),
	)
	editMsg.ReplyMarkup = &keyboard
	bot.Send(editMsg)
}

// Membuat halaman sub-area dinamis (Susun 2 Kolom)
func SendSubAreaPagination(bot *tgbotapi.BotAPI, chatID int64, messageID int, robotName string, area string, currentPage int) {
	allSubArea := AmbilSubAreaUnik(area)

	pageSize := 30
	totalItems := len(allSubArea)
	totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))
	if totalPages < 1 {
		totalPages = 1
	}

	// Hitung slicing item data
	start := (currentPage - 1) * pageSize
	end := start + pageSize
	if end > totalItems {
		end = totalItems
	}

	var items []string
	if start < totalItems {
		items = allSubArea[start:end]
	}

	// Pembuatan daftar penampung tombol biasa
	var listTombol []tgbotapi.InlineKeyboardButton

	// 1. Tambahkan tombol sub-area item
	for _, n := range items {
		// Callback data format: tujuan=ROBOT|AREA|SUBAREA
		cbData := fmt.Sprintf("tujuan=%s|%s|%s", robotName, area, n)
		listTombol = append(listTombol, tgbotapi.NewInlineKeyboardButtonData(n, cbData))
	}

	// 2. Tambahkan tombol navigasi halaman (Prev / Next) jika dibutuhkan
	if currentPage > 1 {
		cbPrev := fmt.Sprintf("kat_%s|%s|page=%d", robotName, area, currentPage-1)
		listTombol = append(listTombol, tgbotapi.NewInlineKeyboardButtonData("⬅️ Prev", cbPrev))
	}
	if currentPage < totalPages {
		cbNext := fmt.Sprintf("kat_%s|%s|page=%d", robotName, area, currentPage+1)
		listTombol = append(listTombol, tgbotapi.NewInlineKeyboardButtonData("Next ➡️", cbNext))
	}

	// 3. Tambahkan tombol Kembali ke daftar kategori robot
	listTombol = append(listTombol, tgbotapi.NewInlineKeyboardButtonData("⬅️ Kembali", fmt.Sprintf("back_to_kat|%s", robotName)))

	// --- LOGIKA SPLIT MENJADI 2 KOLOM (PER_ROW = 2) ---
	var rows [][]tgbotapi.InlineKeyboardButton
	var currentRow []tgbotapi.InlineKeyboardButton

	for i, btn := range listTombol {
		// Khusus untuk tombol "Kembali" atau jika tombol Navigasi ganjil ingin ditaruh penuh 1 baris sendiri
		if btn.Text == "⬅️ Kembali" {
			if len(currentRow) > 0 {
				rows = append(rows, currentRow)
				currentRow = []tgbotapi.InlineKeyboardButton{}
			}
			rows = append(rows, []tgbotapi.InlineKeyboardButton{btn})
			continue
		}

		currentRow = append(currentRow, btn)
		if len(currentRow) == 2 || i == len(listTombol)-1 {
			rows = append(rows, currentRow)
			currentRow = []tgbotapi.InlineKeyboardButton{}
		}
	}

	// Kirim balik payload berupa Edit Message
	text := fmt.Sprintf("📍 Pilih sub area untuk %s (Hal %d/%d)", area, currentPage, totalPages)
	editMsg := tgbotapi.NewEditMessageTextAndMarkup(chatID, messageID, text, tgbotapi.NewInlineKeyboardMarkup(rows...))
	bot.Send(editMsg)
}
