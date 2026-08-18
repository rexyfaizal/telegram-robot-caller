package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// ✅ UPDATE: URL sudah disesuaikan dengan Deployment Versi 2 terbaru kamu (image_bb8d52.png)
const googleSheetWebAppURL = "https://script.google.com/macros/s/AKfycbwVpaLc2Bta0pKajDkgJQGJixyAHEuQJcKgx_mqdAdyxAUmUJ1sdXGousVA4UljqZc_9A/exec"

// handleMessage menangani perintah teks utama dari user (seperti /pilih)
func handleMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	if !message.IsCommand() {
		return
	}

	switch message.Command() {
	case "pilih":
		sendRobotMenu(bot, message.Chat.ID)
	default:
		reply := tgbotapi.NewMessage(message.Chat.ID, "Ketik /pilih untuk memanggil robot.")
		if _, err := bot.Send(reply); err != nil {
			log.Println("Gagal kirim pesan default:", err)
		}
	}
}

// handleCallback menangani respon interaksi tombol inline dari user
func handleCallback(bot *tgbotapi.BotAPI, callback *tgbotapi.CallbackQuery) {
	data := callback.Data
	chatID := callback.Message.Chat.ID
	messageID := callback.Message.MessageID

	// Menghentikan loading status tombol di Telegram user
	if _, err := bot.Request(tgbotapi.NewCallback(callback.ID, "")); err != nil {
		log.Println("Gagal jawab callback:", err)
	}

	// Kembali ke halaman pemilihan awal robot
	if data == "back_robot" {
		editToRobotMenu(bot, chatID, messageID)
		return
	}

	// Trigger ketika user memilih salah satu Robot (Membuka Menu Kategori/Departemen)
	if strings.HasPrefix(data, "robot_") {
		robotName := strings.TrimPrefix(data, "robot_")
		SendKategoriMenu(bot, chatID, messageID, robotName)
		return
	}

	// Kembali dari sub-area ke list kategori utama robot terkait
	if strings.HasPrefix(data, "back_to_kat|") {
		robotName := strings.TrimPrefix(data, "back_to_kat|")
		SendKategoriMenu(bot, chatID, messageID, robotName)
		return
	}

	// Menangani pemilihan kategori & pemindahan halaman sub-area (Pagination)
	if strings.HasPrefix(data, "kat_") {
		cleanData := strings.TrimPrefix(data, "kat_") // Hasil: "GRAVON|GUDANG|page=1"
		parts := strings.Split(cleanData, "|")
		if len(parts) < 3 {
			return
		}
		robotName := parts[0]
		area := parts[1]
		pageInfo := parts[2]

		currentPage := 1
		if strings.HasPrefix(strings.ToLower(pageInfo), "page=") {
			pageStr := strings.Replace(strings.ToLower(pageInfo), "page=", "", 1)
			if p, err := strconv.Atoi(pageStr); err == nil {
				currentPage = p
			}
		}

		SendSubAreaPagination(bot, chatID, messageID, robotName, area, currentPage)
		return
	}

	// Menangani penembakan akhir pemanggilan Robot (Prefix: tujuan=)
	if strings.HasPrefix(data, "tujuan=") {
		cleanData := strings.TrimPrefix(data, "tujuan=") // Hasil: "BRONTO|BUFFER|BUFGM2Line1"
		parts := strings.Split(cleanData, "|")
		if len(parts) != 3 {
			editFinalMessage(bot, chatID, messageID, "❌ Data tujuan tidak lengkap.")
			return
		}

		robotName := parts[0]
		area := parts[1]
		subAreaTarget := parts[2]

		// Eksekusi pemanggilan HTTP API Flask ke Robot
		if err := callRobot(robotName, subAreaTarget); err != nil {
			editFinalMessage(bot, chatID, messageID,
				fmt.Sprintf("❌ Gagal memanggil robot %s ke area %s (%s). Periksa Flask!", robotName, area, subAreaTarget))
			return
		}

		// 📄 PROSES FORMAT WAKTU AMAN (INDONESIAN LOCAL TIME)
		loc, err := time.LoadLocation("Asia/Jakarta")
		if err != nil {
			loc = time.Local
		}
		waktuLokal := time.Now().In(loc)

		hariIndo := map[string]string{
			"Monday": "Senin", "Tuesday": "Selasa", "Wednesday": "Rabu",
			"Thursday": "Kamis", "Friday": "Jumat", "Saturday": "Sabtu", "Sunday": "Minggu",
		}

		bulanIndo := map[string]string{
			"January": "Januari", "February": "Februari", "March": "Maret", "April": "April",
			"May": "Mei", "June": "Juni", "July": "Juli", "August": "Agustus",
			"September": "September", "October": "Oktober", "November": "November", "December": "Desember",
		}

		namaHari := hariIndo[waktuLokal.Format("Monday")]
		namaBulan := bulanIndo[waktuLokal.Format("January")]
		tgl := waktuLokal.Format("2")
		tahun := waktuLokal.Format("2006")
		jamMenitDetik := waktuLokal.Format("15.04.05")

		// ✅ PERBAIKAN: Memastikan string menggunakan 'tahun' (bukan year) agar tidak panic/crash
		waktuKirimFormatted := fmt.Sprintf("%s, %s %s %s %s", namaHari, tgl, namaBulan, tahun, jamMenitDetik)

		// 📝 AMBIL DATA IDENTITAS USER TELEGRAM UNTUK GOOGLE SHEET LOG
		telegramIDStr := strconv.FormatInt(callback.From.ID, 10)

		// Gunakan FirstName / Username sebagai nama pengirim log
		senderName := callback.From.FirstName
		if callback.From.UserName != "" {
			senderName = callback.From.UserName
		}

		// Kirim Log data ke Google Sheet secara Async (Background) agar bot utama tetap responsif
		go func(user, idTelegram, rb, ar, subAr string) {
			payloadData := map[string]string{
				"username":    user,
				"telegram_id": idTelegram,
				"robot":       rb,
				"area":        ar,
				"sub_area":    subAr,
			}
			jsonData, err := json.Marshal(payloadData)
			if err != nil {
				log.Println("[LOG GOOGLE SHEET] Gagal membuat JSON payload:", err)
				return
			}

			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Post(googleSheetWebAppURL, "application/json", bytes.NewBuffer(jsonData))
			if err != nil {
				log.Println("[LOG GOOGLE SHEET] Gagal melakukan POST ke Google Apps Script:", err)
				return
			}
			defer resp.Body.Close()

			log.Println("[LOG GOOGLE SHEET] Log berhasil terkirim!")
		}(senderName, telegramIDStr, robotName, area, subAreaTarget)

		// 🤖 FORMAT NOTIFIKASI SUKSES TELEGRAM
		pesanSukses := fmt.Sprintf(
			"🤖 Robot %s sedang menuju AREA %s (%s).\n\n"+
				"🕒 Waktu mulai: %s\n\n"+
				"Harap tunggu hingga proses selesai 🚗💨",
			robotName, area, subAreaTarget, waktuKirimFormatted,
		)

		editFinalMessage(bot, chatID, messageID, pesanSukses)
		return
	}
}

// sendRobotMenu mengirimkan struktur layout 5 tombol robot saat user mengetik /pilih
func sendRobotMenu(bot *tgbotapi.BotAPI, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "Silakan pilih Robot :")

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("GRAVON", "robot_GRAVON"),
			tgbotapi.NewInlineKeyboardButtonData("STRATO", "robot_STRATO"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("REXEL", "robot_REXEL"),
			tgbotapi.NewInlineKeyboardButtonData("BRONTO", "robot_BRONTO"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("RUGO", "robot_RUGO"),
		),
	)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Println("Gagal kirim menu robot:", err)
	}
}

// editToRobotMenu mengubah isi pesan yang ada menjadi menu 5 robot
func editToRobotMenu(bot *tgbotapi.BotAPI, chatID int64, messageID int) {
	edit := tgbotapi.NewEditMessageText(chatID, messageID, "Silakan pilih Robot :")

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("GRAVON", "robot_GRAVON"),
			tgbotapi.NewInlineKeyboardButtonData("STRATO", "robot_STRATO"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("REXEL", "robot_REXEL"),
			tgbotapi.NewInlineKeyboardButtonData("BRONTO", "robot_BRONTO"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("RUGO", "robot_RUGO"),
		),
	)
	edit.ReplyMarkup = &keyboard

	if _, err := bot.Send(edit); err != nil {
		log.Println("Gagal kembali ke menu robot:", err)
	}
}

// editFinalMessage berfungsi untuk mengubah teks akhir dan menghapus semua tombol di bawahnya
func editFinalMessage(bot *tgbotapi.BotAPI, chatID int64, messageID int, text string) {
	edit := tgbotapi.NewEditMessageText(chatID, messageID, text)
	edit.ReplyMarkup = nil

	if _, err := bot.Send(edit); err != nil {
		log.Println("Gagal edit final message:", err)
	}
}
