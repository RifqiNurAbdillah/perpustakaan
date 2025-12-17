package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"text/template"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/mailersend/mailersend-go"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB
var mu sync.Mutex

var templates *template.Template

type User struct {
	ID             int
	Fullname       string
	Username       string
	Email          string
	Role           string
	ProfilePicture string `db:"profile_picture"` // mapping ke kolom db
	Alamat         string
	Phone          string
	Verified       bool
	IsBlacklisted  bool
}

type BorrowRequest struct {
	BookID int `json:"book_id"`
	UserID int `json:"user_id"`
}

type TransactionResponse struct {
    ID           int    `json:"id"`
    UserName     string `json:"userName"`
    BookTitle    string `json:"bookTitle"`
    BookCode     string `json:"bookCode"`   // <- tambahkan ini
    DateRequested string `json:"dateRequested"`
    DateBorrowed string `json:"dateBorrowed"`
    // field lain yang perlu dikirim
}

type Book struct {
	ID    int
	Title string
	Stock int
	Type  string
}
type EbookHistoryItem struct {
	ID           int    `json:"id"`
	BookID       int    `json:"bookId"`
	Title        string `json:"title"`
	CoverFile    string `json:"coverFile"`
	LastPage     int    `json:"lastPage"`
	DateLastRead string `json:"dateLastRead"`
}

type EbookProgressRequest struct {
	BookID int `json:"bookId"`
	Page   int `json:"page"`
}

type Bookmark struct {
	BookId int `json:"bookId"`
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// Struct untuk JSON Response Feedback
type SuggestionData struct {
	ID             int    `json:"id"`
	UserID         int    `json:"userId"`
	Fullname       string `json:"fullname"`       // Dari table users
	Username       string `json:"username"`       // Dari table users
	ProfilePicture string `json:"profilePicture"` // Dari table users
	Message        string `json:"message"`
	DateSent       string `json:"dateSent"`
	AdminReply     string `json:"adminReply"`
	Status         string `json:"status"`
}

// 1. Handler Halaman (Render HTML berdasarkan Role)
func feedbackPageHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r) // Menggunakan fungsi helper yang sudah ada di main.go
	if user.ID == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	data := struct {
		User  User
		Title string
	}{
		User:  user,
		Title: "Kritik & Saran",
	}

	if user.Role == "admin" {
		renderTemplate(w, "feedback_admin.html", data)
	} else {
		renderTemplate(w, "feedback_member.html", data)
	}
}

// 2. API Handler: GET (Ambil Data) & POST (Kirim Saran)
func feedbackAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	user := getCurrentUser(r)
	if user.ID == 0 {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(Response{Success: false, Message: "Unauthorized"})
		return
	}

	// --- GET: Ambil Daftar Saran ---
	if r.Method == http.MethodGet {
		var rows *sql.Rows
		var err error

		// Query berbeda untuk Admin dan Member
		query := `
			SELECT s.id, s.userId, u.fullname, u.username, u.profile_picture, 
			       s.message, s.dateSent, s.adminReply, s.status
			FROM suggestions s
			JOIN users u ON s.userId = u.id
		`

		if user.Role == "admin" {
			// Admin melihat semua saran, urut dari yang terbaru
			query += ` ORDER BY s.dateSent DESC`
			rows, err = db.Query(query)
		} else {
			// Member hanya melihat saran mereka sendiri
			query += ` WHERE s.userId = ? ORDER BY s.dateSent DESC`
			rows, err = db.Query(query, user.ID)
		}

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
			return
		}
		defer rows.Close()

		var list []SuggestionData
		for rows.Next() {
			var s SuggestionData
			var reply sql.NullString // Handle null reply

			err := rows.Scan(&s.ID, &s.UserID, &s.Fullname, &s.Username, &s.ProfilePicture, &s.Message, &s.DateSent, &reply, &s.Status)
			if err != nil {
				continue
			}
			s.AdminReply = reply.String

			// Fix path gambar jika perlu (sama logicnya dgn handler lain)
			if s.ProfilePicture == "" {
				s.ProfilePicture = "/img/default_user.png"
			} else if !strings.HasPrefix(s.ProfilePicture, "data:") && !strings.HasPrefix(s.ProfilePicture, "uploads/") {
				s.ProfilePicture = "uploads/" + s.ProfilePicture
			}

			list = append(list, s)
		}
		json.NewEncoder(w).Encode(list)
		return
	}

	// --- POST: Kirim Saran Baru (Member Only) ---
	if r.Method == http.MethodPost {
		var input struct {
			Message string `json:"message"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if input.Message == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Message: "Pesan tidak boleh kosong"})
			return
		}

		_, err := db.Exec("INSERT INTO suggestions (userId, message) VALUES (?, ?)", user.ID, input.Message)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Message: "Saran berhasil dikirim"})
		return
	}
}

// 3. API Handler: Reply Saran (Admin Only)
func feedbackReplyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user := getCurrentUser(r)
	if user.Role != "admin" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var input struct {
		ID    int    `json:"id"`
		Reply string `json:"reply"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	_, err := db.Exec("UPDATE suggestions SET adminReply=?, status='sudah dibalas' WHERE id=?", input.Reply, input.ID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
		return
	}

	json.NewEncoder(w).Encode(Response{Success: true, Message: "Balasan terkirim"})
}

// 4. API Handler: Hapus Saran (Admin Only)
func feedbackDeleteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user := getCurrentUser(r)
	if user.Role != "admin" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	idStr := r.URL.Query().Get("id")
	_, err := db.Exec("DELETE FROM suggestions WHERE id=?", idStr)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
		return
	}

	json.NewEncoder(w).Encode(Response{Success: true, Message: "Data dihapus"})
}

// session map sederhana
var sessions = map[string]User{}
var books = map[int]*Book{}

func initDB() {
	var err error

	// ---------------------------------------------------------
	// TAHAP 1: Konek ke MySQL Root untuk Buat Database
	// ---------------------------------------------------------
	// Perhatikan: DSN ini tidak memilih database dulu (setelah / kosong)
	dsnRoot := "root:@tcp(127.0.0.1:3306)/?parseTime=true&loc=Local"
	dbRoot, err := sql.Open("mysql", dsnRoot)
	if err != nil {
		log.Fatal("Gagal konek ke MySQL Root:", err)
	}
	defer dbRoot.Close() // Tutup koneksi root setelah selesai buat DB

	// Buat Database Library_Area_DB jika belum ada
	_, err = dbRoot.Exec("CREATE DATABASE IF NOT EXISTS Library_Area_DB")
	if err != nil {
		log.Fatal("Gagal membuat database:", err)
	}
	fmt.Println("✅ Database 'Library_Area_DB' berhasil dibuat.")

	// ---------------------------------------------------------
	// TAHAP 2: Konek ke Database Library_Area_DB
	// ---------------------------------------------------------
	dsn := "root:@tcp(127.0.0.1:3306)/Library_Area_DB?parseTime=true&loc=Local&time_zone=%27%2B07%3A00%27"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("DB ping error:", err)
	}

	db.Exec("SET time_zone = '+07:00'")

	// --- CREATE TABLES ---

	createUsers := `
	CREATE TABLE IF NOT EXISTS users (
		id INT AUTO_INCREMENT PRIMARY KEY,
		fullname TEXT,
		alamat TEXT,
		phone TEXT,
		email VARCHAR(255) UNIQUE,
		username VARCHAR(100) UNIQUE,
		password TEXT,
		profile_picture LONGTEXT,
		role TEXT,
		otp_code TEXT,
		otp_expires DATETIME,
		verified TINYINT(1) DEFAULT 0,
		is_blacklisted TINYINT(1) DEFAULT 0 
	);`

	createBooks := `
	CREATE TABLE IF NOT EXISTS books (
		id INT AUTO_INCREMENT PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		author VARCHAR(255),
		isbn VARCHAR(50),
		publisher VARCHAR(255),
		year INT,
		genre TEXT,
		category VARCHAR(50),
		type ENUM('Buku Fisik','Ebook','Fisik & Ebook') DEFAULT 'Buku Fisik',
		location VARCHAR(255),
		stock INT DEFAULT 1,
		stockMax INT DEFAULT 1,
		fineAmount INT DEFAULT 0,
		description TEXT,
		coverFile VARCHAR(255),
		ebookFile VARCHAR(255),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	createTransactions := `
	CREATE TABLE IF NOT EXISTS transactions (
		id INT AUTO_INCREMENT PRIMARY KEY,
		book_id INT NOT NULL,
		user_id INT NOT NULL,
		book_code VARCHAR(50) NULL,
		book_code_history JSON NULL,
		status ENUM('DIAJUKAN','DISETUJUI','DIPINJAM','DIKEMBALIKAN','DITOLAK','DIBATALKAN','HILANG') DEFAULT 'DIAJUKAN',
		dateRequested DATETIME DEFAULT CURRENT_TIMESTAMP,
		dateApproved DATETIME NULL,
		dateBorrowed DATETIME NULL,
		dateDue DATETIME NULL,
		dateReturned DATETIME NULL,
		dateRejected DATETIME NULL,
		dateCanceled DATETIME NULL,
		dateLost DATETIME NULL,
		fineTotal DECIMAL(10,2) DEFAULT 0.00,
		finePerDay DECIMAL(10,2) DEFAULT 0.00,
		firstFine DECIMAL(10,2) DEFAULT 0.00,
		activityLog JSON NULL,
		FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		UNIQUE KEY unique_book_code_per_book (book_id, book_code)
	);`

	createEbook_history := `
	CREATE TABLE IF NOT EXISTS ebook_history (
		id INT(10) AUTO_INCREMENT PRIMARY KEY,
		userId INT(10) NOT NULL,
		bookId INT(10) NOT NULL,
		dateLastRead DATETIME DEFAULT CURRENT_TIMESTAMP,
		lastPage INT(5) DEFAULT 0,
		FOREIGN KEY (userId) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (bookId) REFERENCES books(id) ON DELETE CASCADE,
		UNIQUE KEY unique_user_book (userId, bookId)
	);`

	createBookmarks := `
	CREATE TABLE IF NOT EXISTS bookmarks (
		id INT AUTO_INCREMENT PRIMARY KEY,
		userId INT NOT NULL,
		bookId INT NOT NULL,
		FOREIGN KEY (userId) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (bookId) REFERENCES books(id) ON DELETE CASCADE,
		UNIQUE KEY unique_user_book (userId, bookId)
	);`

	createSuggestions := `
	CREATE TABLE IF NOT EXISTS suggestions (
		id INT AUTO_INCREMENT PRIMARY KEY,
		userId INT NOT NULL,
		message TEXT NOT NULL,
		dateSent DATETIME DEFAULT CURRENT_TIMESTAMP,
		adminReply TEXT,
		status ENUM('belum dibalas', 'sudah dibalas') DEFAULT 'belum dibalas',
		FOREIGN KEY (userId) REFERENCES users(id) ON DELETE CASCADE
	);`

	// Eksekusi pembuatan tabel
	if _, err = db.Exec(createUsers); err != nil {
		log.Fatal("Error create users:", err)
	}
	if _, err = db.Exec(createBooks); err != nil {
		log.Fatal("Error create books:", err)
	}
	if _, err = db.Exec(createTransactions); err != nil {
		log.Fatal("Error create loans:", err)
	}
	if _, err = db.Exec(createEbook_history); err != nil {
		log.Fatal("Error create ebook_history:", err)
	}
	if _, err = db.Exec(createBookmarks); err != nil {
		log.Fatal("Error create bookmarks:", err)
	}
	if _, err = db.Exec(createSuggestions); err != nil {
		log.Fatal("Error create suggestions:", err)
	}

	fmt.Println("✅ Tabel-tabel berhasil dipastikan ada.")

	// ---------------------------------------------------------
	// TAHAP 3: Reset Auto Increment (Optional)
	// ---------------------------------------------------------
	fmt.Println("🔧 Mencoba memperbaiki Auto Increment users...")
	_, err = db.Exec("ALTER TABLE users AUTO_INCREMENT = 1")
	if err != nil {
		fmt.Printf("❌ Gagal memperbaiki Auto Increment (bisa diabaikan): %v\n", err)
	} else {
		fmt.Println("✅ Auto Increment berhasil diperbaiki.")
	}

	// ---------------------------------------------------------
	// TAHAP 4: Auto Create Admin Account
	// ---------------------------------------------------------
	var adminEmailCheck string
	// Cek apakah admin dengan email ini sudah ada
	err = db.QueryRow("SELECT email FROM users WHERE email = ?", "archelscuritypw@gmail.com").Scan(&adminEmailCheck)

	if err == sql.ErrNoRows {
		// Jika belum ada, buat akun admin baru
		log.Println("⚙️ Membuat akun Admin Default...")

		password := "admin123"
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

		_, err := db.Exec(`
			INSERT INTO users(fullname, username, email, password, role, verified, alamat, phone, profile_picture)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			"Administrator",                  // Fullname
			"admin",                          // Username
			"archelscuritypw@gmail.com",      // Email
			string(hashedPassword),           // Password Hash
			"admin",                          // Role
			true,                             // Verified (Langsung true)
			"Perpustakaan Pusat",             // Alamat
			"081234567890",                   // Phone
			"uploads/users/default_user.png", // Foto default
		)

		if err != nil {
			log.Println("❌ Gagal membuat akun admin:", err)
		} else {
			fmt.Println("✅ Akun Admin Berhasil Dibuat!")
			fmt.Println("   User: admin")
			fmt.Println("   Pass: admin123")
			fmt.Println("   Email: archelscuritypw@gmail.com")
		}
	} else {
		fmt.Println("ℹ️ Akun Admin sudah ada, melewati pembuatan.")
	}

	//Refresh statistik tabel
	db.Exec("ANALYZE TABLE users")
	db.Exec("OPTIMIZE TABLE users")
	fmt.Println("✅ Tables ensured (created if not exists).")
}

func main() {
	initDB()
	defer db.Close()

	ensureUploadFolders()

	fmt.Println("🚀 Database siap dipakai.")

	var err error
	templates, err = template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal("Gagal memuat template:", err)
	}
	http.HandleFunc("/", memberHandler)
	// fungsi pinja
	http.HandleFunc("/pinjambuku", handleBorrowBook)

	http.HandleFunc("/api/member/borrow", handleBorrowBook)
	http.HandleFunc("/api/books/random", randomBooksHandler)
	http.HandleFunc("/api/books/popular", popularBooksHandler)
	// static file
	http.Handle("/js/", http.StripPrefix("/js/", http.FileServer(http.Dir("./js"))))

	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("./css"))))

	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	http.Handle("/img/", http.StripPrefix("/img/", http.FileServer(http.Dir("./img"))))

	// login
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			renderTemplate(w, "login.html", nil)
		} else {
			loginHandler(w, r)
		}
	})

	// logout
	http.HandleFunc("/logout", logoutHandler)

	// reset pass
	http.HandleFunc("/profile/reset-password-admin", profileResetPasswordHandler)


	http.HandleFunc("/profile/edit-photo", profileEditPhotoHandler)
	// register
	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			registerPage(w, r)
		} else {
			registerHandler(w, r)
		}
	})

	http.HandleFunc("/otp", otpPageHandler)  
	http.HandleFunc("/verify-otp", verifyOTPHandler)
	http.HandleFunc("/api/resend-otp", resendOTPHandler)
	http.HandleFunc("/forgot_password", forgotPasswordPage)

	http.HandleFunc("/reset_password", resetPasswordPage)

	// tambah buku
	http.HandleFunc("/add-book", addBookHandler)

	http.HandleFunc("/books", listBooksHandler)

	// hapus buku
	http.HandleFunc("/books/", deleteBookByIDHandler)

	// uPDATE BUKU
	http.HandleFunc("/books/update", updateBookHandler)

	http.HandleFunc("/buka_buku_admin.html", bukaBukuAdminHandler)

	http.HandleFunc("/buka_buku_member.html", bukaBukuMemberHandler)

	// cek role
	http.HandleFunc("/admin", adminHandler)
	http.HandleFunc("/member", memberHandler)

	// --- Manajemen Anggota ---
	http.HandleFunc("/manajemen_anggota", manajemenAnggotaHandler)
	http.HandleFunc("/api/members", apiMembersHandler)
	http.HandleFunc("/api/members/blacklist", apiBlacklistHandler)
	http.HandleFunc("/api/members/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

		if len(parts) == 4 && parts[3] == "role" && r.Method == http.MethodPut {
			// PUT /api/members/{id}/role
			id, err := strconv.Atoi(parts[2])
			if err != nil {
				http.Error(w, "Invalid user ID", http.StatusBadRequest)
				return
			}
			apiUpdateRoleHandler(w, r, id)
		} else if len(parts) == 3 && r.Method == http.MethodDelete {
			// DELETE /api/members/{id}
			id, err := strconv.Atoi(parts[2])
			if err != nil {
				http.Error(w, "Invalid user ID", http.StatusBadRequest)
				return
			}
			apiDeleteUserHandler(w, r, id)
		} else {
			http.Error(w, "Not found", http.StatusNotFound)
		}
	})

	// Pengaju7an pinjam
	http.HandleFunc("/pengajuan_pinjam", pengajuanPinjamHandler)

	// riwayat pinjam
	http.HandleFunc("/api/riwayat-pinjam", riwayatPinjamHandler)

	// Endpoint riwayat pinjam member
	http.HandleFunc("/api/member/riwayat-pinjam/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			// Tetap memanggil riwayatPinjamHandler yang lama
			riwayatPinjamHandler(w, r)
		case http.MethodPatch:
			// Panggil cancelBorrowHandler agar stok dikembalikan saat dibatalkan
			cancelBorrowHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Admin tambah anggota
	http.HandleFunc("/admin/tambah_anggota", adminTambahAnggotaHandler)

	// Ebook
	http.HandleFunc("/ebook", ebookHandler)
	http.HandleFunc("/baca_buku", bacaBukuPageHandler)

	// API Ebook Progress & History
	http.HandleFunc("/api/ebook/history", ebookHistoryAPIHandler)   // GET (List), DELETE (Hapus satu)
	http.HandleFunc("/api/ebook/progress", ebookProgressAPIHandler) // POST (Simpan), GET (Ambil last page)
	// bookmark
	http.HandleFunc("/bookmark", bookmarkHandler)
	http.HandleFunc("/bookmark/status", checkBookmarkHandler)
	http.HandleFunc("/bookmarkpage", bookmarkPageHandler)
	http.HandleFunc("/api/bookmarks", getBookmarksHandler)
	// --- FEEDBACK / KRITIK SARAN ---
	// Halaman Page
	http.HandleFunc("/feedback", feedbackPageHandler)

	// API Endpoints
	http.HandleFunc("/api/feedback", feedbackAPIHandler)           // GET (List) & POST (Submit)
	http.HandleFunc("/api/feedback/reply", feedbackReplyHandler)   // POST (Admin Reply)
	http.HandleFunc("/api/feedback/delete", feedbackDeleteHandler) // DELET

// riwayat user dashboard admin
http.HandleFunc("/api/admin/daftar-pinjam/", func(w http.ResponseWriter, r *http.Request) {
	cleanPath := strings.TrimSuffix(r.URL.Path, "/")

	switch r.Method {
	case http.MethodGet:
		if cleanPath == "/api/admin/daftar-pinjam" {
			adminListTransactionsHandler(w, r)
			return
		}
		http.Error(w, "Not Found", http.StatusNotFound)
		return

	case http.MethodPatch:
		// Ambil ID dari URL
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 5 {
			http.Error(w, "ID tidak ditemukan", http.StatusBadRequest)
			return
		}
		idStr := parts[4]
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "ID invalid", http.StatusBadRequest)
			return
		}

		var payload struct {
			Status   string `json:"status"`
			BookCode string `json:"bookCode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Invalid body", http.StatusBadRequest)
			return
		}

		// Validasi Status
		validStatuses := map[string]bool{
			"DISETUJUI":    true,
			"DIPINJAM":     true,
			"DITOLAK":      true,
			"DIKEMBALIKAN": true,
			"DIBATALKAN":   true,
			"HILANG":       true,
		}
		if !validStatuses[payload.Status] {
			http.Error(w, "Status tidak valid", http.StatusBadRequest)
			return
		}

		switch payload.Status {
		case "DISETUJUI":
			_, err = db.Exec("UPDATE transactions SET status=?, dateApproved=NOW() WHERE id=?", payload.Status, id)

		case "DIPINJAM":
			if payload.BookCode == "" {
				http.Error(w, "Kode buku wajib diisi", http.StatusBadRequest)
				return
			}
			now := time.Now()
			dateDue := now.AddDate(0, 0, 7).Format("2006-01-02 15:04:05")

			// Pindahkan book_code ke history
			_, err = db.Exec(`
				UPDATE transactions
				SET status=?, book_code=?, book_code_history=IFNULL(book_code_history, ?), dateBorrowed=NOW(), dateDue=?, fineTotal=0, finePerDay=5000, firstFine=10000
				WHERE id=?
			`, payload.Status, payload.BookCode, payload.BookCode, dateDue, id)

		case "DITOLAK":
			tx, _ := db.Begin()
			var bookID int
			tx.QueryRow("SELECT book_id FROM transactions WHERE id=?", id).Scan(&bookID)
			tx.Exec("UPDATE transactions SET status=?, dateRejected=NOW() WHERE id=?", payload.Status, id)
			tx.Exec("UPDATE books SET stockMax = stockMax + 1 WHERE id=?", bookID)
			err = tx.Commit()

		case "DIBATALKAN":
			tx, _ := db.Begin()
			var bookID int
			tx.QueryRow("SELECT book_id FROM transactions WHERE id=?", id).Scan(&bookID)
			tx.Exec("UPDATE transactions SET status=?, dateCanceled=NOW() WHERE id=?", payload.Status, id)
			tx.Exec("UPDATE books SET stockMax = stockMax + 1 WHERE id=?", bookID)
			err = tx.Commit()

		case "DIKEMBALIKAN":
			// Pindahkan book_code ke history dan kosongkan book_code
			_, err = db.Exec(`
				UPDATE transactions
				SET status=?, book_code_history=IFNULL(book_code_history, book_code), book_code=NULL, dateReturned=NOW()
				WHERE id=?
			`, payload.Status, id)
			if err == nil {
				var bookID int
				db.QueryRow("SELECT book_id FROM transactions WHERE id=?", id).Scan(&bookID)
				db.Exec("UPDATE books SET stockMax = stockMax + 1 WHERE id=?", bookID)
			}

		case "HILANG":
			// Jangan pindahkan book_code ke history
			var bookPrice int
			var currentFine float64
			err = db.QueryRow(`
				SELECT COALESCE(b.fineAmount,0), COALESCE(t.fineTotal,0)
				FROM transactions t
				JOIN books b ON t.book_id = b.id
				WHERE t.id=?
			`, id).Scan(&bookPrice, &currentFine)
			if err == nil {
				finalTotal := currentFine + float64(bookPrice)
				_, err = db.Exec(`
					UPDATE transactions
					SET status=?, fineTotal=?, dateLost=NOW()
					WHERE id=?
				`, payload.Status, finalTotal, id)
			}
		}

		if err != nil {
			log.Println("Error update status:", err)
			http.Error(w, "Kode Buku Sudah Dipinjam/Hilang", http.StatusInternalServerError)
			return
		}

		updateFineTotals()
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Status berhasil diubah"))

	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
})

	// Manajemen Pinjam
	http.HandleFunc("/manajemen_pinjam", manajemenPengajuanHandler)

	// --- Mulai server ---
	fmt.Println("🚀 Server jalan di http://localhost:3030")
	log.Fatal(http.ListenAndServe(":3030", nil))

}

func renderTemplate(w http.ResponseWriter, name string, data interface{}) {
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		http.Error(w, "Gagal memuat template", http.StatusInternalServerError)
		return
	}
	err = tmpl.ExecuteTemplate(w, name, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func ensureUploadFolders() {
	paths := []string{
		"uploads",
		"uploads/covers",
		"uploads/ebooks",
		"uploads/users",
	}

	for _, path := range paths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			err := os.MkdirAll(path, os.ModePerm)
			if err != nil {
				log.Fatalf("Gagal membuat folder %s: %v", path, err)
			}
			fmt.Println("✅ Folder dibuat:", path)
		}
	}

	// Salin default_user.png jika belum ada
	defaultFile := "uploads/users/default_user.png"
	if _, err := os.Stat(defaultFile); os.IsNotExist(err) {
		src, err := os.Open("img/default_user.png")
		if err != nil {
			log.Println("⚠ Warning: img/default_user.png tidak ditemukan")
			return
		}
		defer src.Close()

		dst, err := os.Create(defaultFile)
		if err != nil {
			log.Println("⚠ Gagal membuat default_user.png di uploads/users/")
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, src); err != nil {
			log.Println("⚠ Gagal menyalin default_user.png:", err)
		} else {
			fmt.Println("✅ default_user.png berhasil disalin ke uploads/users/")
		}
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	var id int
	var fullname, email, profilePicture, passwordHash, role string
	var verified, isBlacklisted bool // tambah variabel isBlacklisted

	err := db.QueryRow(`
		SELECT id, fullname, email, profile_picture, password, role, verified, is_blacklisted
		FROM users
		WHERE username = ?`, username).
		Scan(&id, &fullname, &email, &profilePicture, &passwordHash, &role, &verified, &isBlacklisted)
	if err == sql.ErrNoRows {
		http.SetCookie(w, &http.Cookie{
			Name:   "login_error",
			Value:  "Username atau password tidak sesuai",
			Path:   "/login",
			MaxAge: 60,
		})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return

	} else if err != nil {
		http.SetCookie(w, &http.Cookie{
			Name:   "login_error",
			Value:  "Database error",
			Path:   "/login",
			MaxAge: 60,
		})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// cek password
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
	if err != nil {
		http.SetCookie(w, &http.Cookie{
			Name:   "login_error",
			Value:  "Username atau password tidak sesuai",
			Path:   "/login",
			MaxAge: 60,
		})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if isBlacklisted {
		http.SetCookie(w, &http.Cookie{
			Name:   "login_error",
			Value:  "Akun Anda telah di-blacklist karena pelanggaran. Silakan hubungi admin perpustakaan.",
			Path:   "/login",
			MaxAge: 60,
		})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if !verified {
		http.SetCookie(w, &http.Cookie{
			Name:   "login_error",
			Value:  "Akun belum diverifikasi",
			Path:   "/login",
			MaxAge: 60,
		})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// login sukses
	user := User{
		ID:             id,
		Username:       username,
		Fullname:       fullname,
		Email:          email,
		Role:           role,
		ProfilePicture: profilePicture,
	}

	sessionID := strconv.FormatInt(time.Now().UnixNano(), 36)
	sessions[sessionID] = user

	http.SetCookie(w, &http.Cookie{
		Name:  "session_id",
		Value: sessionID,
		Path:  "/",
	})

	if role == "admin" {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/member", http.StatusSeeOther)
	}
}

// logout
func logoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		// hapus session
		delete(sessions, cookie.Value)

		// hapus cookie
		http.SetCookie(w, &http.Cookie{
			Name:   "session_id",
			Value:  "",
			Path:   "/",
			MaxAge: -1,
		})
	}

	http.Redirect(w, r, "/member", http.StatusSeeOther)
}

// --- admin handler ---
func adminHandler(w http.ResponseWriter, r *http.Request) {
    cookie, err := r.Cookie("session_id")
    if err != nil {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    user, ok := sessions[cookie.Value]
    if !ok || user.Role != "admin" {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    // Pastikan profile picture selalu valid
    if user.ProfilePicture == "" {
        user.ProfilePicture = "uploads/users/default_user.png"
    } else if !strings.HasPrefix(user.ProfilePicture, "data:") && !strings.HasPrefix(user.ProfilePicture, "uploads/") {
        user.ProfilePicture = "uploads/" + user.ProfilePicture
    }

    // Tambahkan timestamp untuk cache-busting
    timestamp := time.Now().Unix()

    data := struct {
        User      User
        Timestamp int64
    }{
        User:      user,
        Timestamp: timestamp,
    }

    page := r.URL.Query().Get("page")
    templateName := "dashboard_admin.html"
    if page == "buka_buku" {
        templateName = "buka_buku_admin.html"
    }

    renderTemplate(w, templateName, data)
}

// --- member handler ---
func memberHandler(w http.ResponseWriter, r *http.Request) {
	// Default User sebagai "Pengunjung" (Guest)
	user := User{
		ID:             0, // ID 0 menandakan belum login
		Fullname:       "Pengunjung",
		Username:       "Guest",
		Email:          "-",
		Role:           "guest",
		ProfilePicture: "uploads/users/default_user.png", // Default foto
	}

	// Cek Cookie Session
	cookie, err := r.Cookie("session_id")
	if err == nil {
		// Jika ada cookie, cek apakah valid di map sessions
		if u, ok := sessions[cookie.Value]; ok {
			// Pastikan yang login bukan admin (opsional, tergantung logic app Anda)
			if u.Role == "member" {
				user = u
			}
		}
	}

	// Logic Path Gambar (Sama seperti sebelumnya)
	if user.ProfilePicture == "" {
		user.ProfilePicture = "uploads/users/default_user.png"
	} else if !strings.HasPrefix(user.ProfilePicture, "data:") && !strings.HasPrefix(user.ProfilePicture, "uploads/") {
		user.ProfilePicture = "uploads/" + user.ProfilePicture
	}

	// Kirim data ke template
	data := struct {
		User User
	}{
		User: user,
	}

	renderTemplate(w, "dashboard_member.html", data)
}

// register
func registerPage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/register.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, map[string]interface{}{"Error": ""})
}

// Handler register
func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		// Render halaman daftar tanpa error
		renderTemplate(w, "register.html", map[string]interface{}{"Error": ""})
		return
	}

	err := r.ParseForm()
	if err != nil {
		renderTemplate(w, "register.html", map[string]interface{}{"Error": "Gagal membaca form."})
		return
	}

	// Tangkap data form
	nama := r.FormValue("nama")
	alamat := r.FormValue("alamat")
	nohp := r.FormValue("nohp")
	email := strings.TrimSpace(r.FormValue("email"))
	profilePictureData := r.FormValue("profile_picture_data")

	username := r.FormValue("username")
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")

	// Validasi username
	var existingUserEmail string
	err = db.QueryRow("SELECT email FROM users WHERE username = ?", username).Scan(&existingUserEmail)
	if err == nil && existingUserEmail != email {
		renderTemplate(w, "register.html", map[string]interface{}{
			"Error": "Username sudah digunakan, silakan pilih yang lain.",
		})
		return
	}

	// Validasi password
	if password != confirmPassword {
		renderTemplate(w, "register.html", map[string]interface{}{
			"Error": "Password dan konfirmasi tidak sama.",
		})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		renderTemplate(w, "register.html", map[string]interface{}{
			"Error": "Gagal mengolah password.",
		})
		return
	}

	// Generate OTP & expired
	otp := generateOTP()
	expires := time.Now().Add(5 * time.Minute)

	// Cek apakah user sudah ada
	var userID int
	var verified bool
	err = db.QueryRow("SELECT id, verified FROM users WHERE email = ?", email).Scan(&userID, &verified)
	if err != nil && err != sql.ErrNoRows {
		renderTemplate(w, "register.html", map[string]interface{}{
			"Error": "Database error: " + err.Error(),
		})
		return
	}

	if err == sql.ErrNoRows {
		// INSERT USER BARU
		_, err := db.Exec(`
			INSERT INTO users(fullname, alamat, phone, email, username, password, role, otp_code, otp_expires, verified, profile_picture)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			nama, alamat, nohp, email, username, string(hashedPassword),
			"member", otp, expires, false, profilePictureData,
		)
		if err != nil {
			log.Println("Gagal insert user:", err)
			renderTemplate(w, "register.html", map[string]interface{}{
				"Error": "Gagal mendaftar: " + err.Error(),
			})
			return
		}
	} else {
		// USER SUDAH ADA, cek status
		if verified {
			renderTemplate(w, "register.html", map[string]interface{}{
				"Error": "Email ini sudah terdaftar dan aktif. Silakan login.",
			})
			return
		}
		// UPDATE USER
		_, err := db.Exec(`
			UPDATE users
			SET fullname=?, alamat=?, phone=?, username=?, password=?, otp_code=?, otp_expires=?, profile_picture=?
			WHERE id=?`,
			nama, alamat, nohp, username, string(hashedPassword), otp, expires, profilePictureData, userID,
		)
		if err != nil {
			log.Println("Gagal update user:", err)
			renderTemplate(w, "register.html", map[string]interface{}{
				"Error": "Gagal memperbarui data user.",
			})
			return
		}
	}

	// Kirim OTP
	log.Printf("DEBUG - Kirim OTP ke email: '%s'\n", email)
	err = sendEmailOTP(email, otp)
	if err != nil {
		renderTemplate(w, "register.html", map[string]interface{}{
			"Error": "Gagal mengirim email OTP: " + err.Error(),
		})
		return
	}

	// Redirect ke halaman OTP
	http.Redirect(w, r, "/otp?email="+url.QueryEscape(email), http.StatusSeeOther)
}

func otpPageHandler(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	if email == "" {
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}

	var otpExpires time.Time
	err := db.QueryRow("SELECT otp_expires FROM users WHERE email = ? AND verified = false", email).Scan(&otpExpires)
	if err != nil {
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}

	data := map[string]interface{}{
		"Email":      email,
		"OtpExpires": otpExpires.Format(time.RFC3339),
	}
	templates.ExecuteTemplate(w, "otp.html", data)
}

func generateOTP() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func sendEmailOTP(to, otp string) error {
	// Inisialisasi MailerSend dengan API Key
	ms := mailersend.NewMailersend(
		"mlsn.",
	)

	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// --- TEMPLATE HTML ESTETIK ---
	htmlBody := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<head>
		<style>
			body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: #f4f4f7; margin: 0; padding: 0; }
			.email-container { max-width: 500px; margin: 40px auto; background-color: #ffffff; border-radius: 12px; box-shadow: 0 4px 15px rgba(0,0,0,0.05); overflow: hidden; }
			.header { background: linear-gradient(135deg, #4f46e5, #3b82f6); padding: 30px; text-align: center; color: white; }
			.header h1 { margin: 0; font-size: 24px; font-weight: 700; letter-spacing: 1px; }
			.content { padding: 30px; text-align: center; color: #333; }
			.otp-box { background-color: #f0f4ff; color: #4f46e5; font-size: 32px; font-weight: 800; letter-spacing: 8px; padding: 15px; margin: 20px 0; border-radius: 8px; border: 2px dashed #c7d2fe; display: inline-block; }
			.footer { background-color: #f9fafb; padding: 15px; text-align: center; font-size: 12px; color: #9ca3af; border-top: 1px solid #e5e7eb; }
			.warning { font-size: 13px; color: #6b7280; margin-top: 20px; }
		</style>
	</head>
	<body>
		<div class="email-container">
			<div class="header">
				<h1>🔐 Verifikasi Akun</h1>
			</div>
			<div class="content">
				<p style="font-size: 16px; margin-bottom: 20px;">Halo,</p>
				<p style="margin-bottom: 10px;">Gunakan kode berikut untuk memverifikasi akun <strong>Libra (Library Area)</strong> Anda. Kode ini berlaku selama 5 menit.</p>
				
				<div class="otp-box">%s</div>
				
				<p class="warning">JANGAN berikan kode ini kepada siapa pun, termasuk pihak perpustakaan. Abaikan jika Anda tidak merasa mendaftar.</p>
			</div>
			<div class="footer">
				&copy; %d Libra Library System. All rights reserved.
			</div>
		</div>
	</body>
	</html>
	`, otp, time.Now().Year())

	// Text fallback untuk email client yang tidak mendukung HTML
	textBody := "Halo,\n\nKode OTP Anda adalah: " + otp + "\n\nKode berlaku selama 5 menit. Jangan berikan kode ini kepada siapa pun."

	// Konfigurasi pengirim
	from := mailersend.From{
		Name:  "noreplyscurity_Library_Area",
		Email: "no-r",
	}

	// Konfigurasi penerima
	recipients := []mailersend.Recipient{
		{
			Name:  to,
			Email: to,
		},
	}

	// Buat message
	message := ms.Email.NewMessage()
	message.SetFrom(from)
	message.SetRecipients(recipients)
	message.SetSubject("Kode Verifikasi Login - Libra")
	message.SetHTML(htmlBody)
	message.SetText(textBody)

	// Kirim email
	_, err := ms.Email.Send(ctx, message)
	if err != nil {
		return fmt.Errorf("Gagal mengirim email OTP: %w", err)
	}

	return nil
}


// Handler verifikasi OTP
// Handler verifikasi OTP
func verifyOTPHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		// Jika bukan POST, tampilkan halaman OTP kosong
		templates.ExecuteTemplate(w, "otp.html", map[string]interface{}{
			"Email":      "",
			"OtpExpires": time.Now().Add(5 * time.Minute).Format(time.RFC3339),
			"Error":      "",
		})
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Gagal membaca form", http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	otpInput := r.FormValue("otp")

	// Ambil data OTP dari DB
	var otpCode string
	var otpExpires time.Time
	err = db.QueryRow("SELECT otp_code, otp_expires FROM users WHERE email = ? AND verified = false", email).Scan(&otpCode, &otpExpires)

	// Fungsi helper untuk menampilkan halaman OTP dengan pesan error
	renderOTPPageWithError := func(errMsg string) {
		data := map[string]interface{}{
			"Email":      email,
			"OtpExpires": otpExpires.Format(time.RFC3339),
			"Error":      errMsg,
		}
		templates.ExecuteTemplate(w, "otp.html", data)
	}

	if err != nil {
		// Email tidak ditemukan atau sudah verified
		renderOTPPageWithError("Email tidak ditemukan atau akun sudah aktif.")
		return
	}

	// Validasi waktu OTP
	if time.Now().After(otpExpires) {
		renderOTPPageWithError("Kode OTP sudah kedaluwarsa. Silakan kirim ulang.")
		return
	}

	// Validasi kode OTP
	if otpInput != otpCode {
		renderOTPPageWithError("Kode OTP salah! Silakan periksa kembali.")
		return
	}

	// OTP valid, update status verified
	_, err = db.Exec("UPDATE users SET verified = ? WHERE email = ?", true, email)
	if err != nil {
		renderOTPPageWithError("Gagal memperbarui status verifikasi.")
		return
	}

	// Tampilkan halaman sukses langsung tanpa redirect
	templates.ExecuteTemplate(w, "success.html", nil)
}

// --- FORGOT PASSWORD ---

// 1️⃣ Halaman lupa password
func forgotPasswordPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, _ := template.ParseFiles("templates/forgot_password.html")
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		email := strings.TrimSpace(r.FormValue("email"))

		// Cek apakah email ada di database
		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email=?)", email).Scan(&exists)
		if err != nil {
			http.Error(w, "Kesalahan server", http.StatusInternalServerError)
			return
		}
		if !exists {
			http.Error(w, "Email tidak ditemukan", http.StatusBadRequest)
			return
		}

		// Generate OTP dan kirim ke email
		otp := generateOTP()
		expires := time.Now().Add(5 * time.Minute)

		_, err = db.Exec("UPDATE users SET otp_code=?, otp_expires=? WHERE email=?", otp, expires, email)
		if err != nil {
			http.Error(w, "Gagal menyimpan OTP", http.StatusInternalServerError)
			return
		}

		err = sendEmailOTP(email, otp)
		if err != nil {
			http.Error(w, "Gagal mengirim OTP: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Arahkan ke halaman reset password
		http.Redirect(w, r, "/reset_password?email="+email, http.StatusSeeOther)
	}
}

// 2️⃣ Halaman reset password
func resetPasswordPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		email := r.URL.Query().Get("email")
		tmpl, _ := template.ParseFiles("templates/reset_password.html")
		tmpl.Execute(w, map[string]string{"Email": email})
		return
	}

	if r.Method == http.MethodPost {
		email := strings.TrimSpace(r.FormValue("email"))
		otp := r.FormValue("otp")
		newPassword := r.FormValue("new_password")

		var otpCode string
		var otpExpires time.Time

		err := db.QueryRow("SELECT otp_code, otp_expires FROM users WHERE email=?", email).Scan(&otpCode, &otpExpires)
		if err != nil {
			http.Error(w, "Email tidak ditemukan", http.StatusBadRequest)
			return
		}

		// Validasi OTP
		if time.Now().After(otpExpires) {
			http.Error(w, "Kode OTP sudah kedaluwarsa", http.StatusBadRequest)
			return
		}

		if otp != otpCode {
			http.Error(w, "Kode OTP salah", http.StatusBadRequest)
			return
		}

		// Hash password baru
		hashed, _ := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		_, err = db.Exec("UPDATE users SET password=?, otp_code=NULL, otp_expires=NULL WHERE email=?", string(hashed), email)
		if err != nil {
			http.Error(w, "Gagal memperbarui password", http.StatusInternalServerError)
			return
		}

		tmpl, _ := template.ParseFiles("templates/reset_success.html")
		tmpl.Execute(w, nil)
	}
}
func resendOTPHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Method salah"})
		return
	}

	var input struct {
		Email string `json:"email"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	otp := generateOTP()
	expires := time.Now().Add(5 * time.Minute)

	// Update OTP baru di DB
	res, err := db.Exec("UPDATE users SET otp_code=?, otp_expires=? WHERE email=?", otp, expires, input.Email)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Database error"})
		return
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Email tidak ditemukan"})
		return
	}

	// Kirim Email
	go sendEmailOTP(input.Email, otp) // Gunakan goroutine agar tidak blocking

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"message":    "Kode OTP baru telah dikirim",
		"newExpires": expires.Format(time.RFC3339),
	})
}

// Handler tambah buku
func addBookHandler(w http.ResponseWriter, r *http.Request) {
	type JSONResponse struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}

	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(JSONResponse{false, "Method not allowed"})
		return
	}

	// Parse form 20MB
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(JSONResponse{false, "Gagal membaca form: " + err.Error()})
		return
	}

	// Ambil data text
	title := r.FormValue("title")
	author := r.FormValue("author")
	year := r.FormValue("year")
	genre := r.FormValue("genre")
	category := r.FormValue("category")
	bookType := r.FormValue("type") // "Buku Fisik", "Ebook", "Fisik & Ebook"
	location := r.FormValue("location")
	description := r.FormValue("description")

	// Konversi angka
	stockMax, _ := strconv.Atoi(r.FormValue("stockMax"))
	fineAmount, _ := strconv.Atoi(r.FormValue("fineAmount"))

	// --- 1. VALIDASI FILE EBOOK (WAJIB & HARUS PDF) ---
	var ebookPath string
	if bookType == "Ebook" || bookType == "Fisik & Ebook" {
		ebookFile, ebookHeader, err := r.FormFile("ebook")
		if err != nil {
			// Jika file tidak ada
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(JSONResponse{false, "Untuk tipe Ebook/Fisik & Ebook, file PDF wajib diunggah!"})
			return
		}
		defer ebookFile.Close()

		// Cek Ekstensi
		ext := strings.ToLower(filepath.Ext(ebookHeader.Filename))
		if ext != ".pdf" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(JSONResponse{false, "Ganti file dengan format PDF!"})
			return
		}

		// Simpan dengan Nama Unik
		uniqueName := fmt.Sprintf("ebook_%d%s", time.Now().UnixNano(), ext)
		ebookPath = "uploads/ebooks/" + uniqueName

		os.MkdirAll("uploads/ebooks", os.ModePerm)
		dst, err := os.Create(ebookPath)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(JSONResponse{false, "Gagal simpan ebook"})
			return
		}
		defer dst.Close()
		io.Copy(dst, ebookFile)
	} else {
		// Jika Buku Fisik, pastikan ebookPath kosong
		ebookPath = ""
	}

	// --- 2. UPLOAD COVER (NAMA UNIK) ---
	var coverPath string
	coverFile, coverHeader, err := r.FormFile("cover")
	if err == nil {
		defer coverFile.Close()
		ext := strings.ToLower(filepath.Ext(coverHeader.Filename))
		uniqueName := fmt.Sprintf("cover_%d%s", time.Now().UnixNano(), ext)
		coverPath = "uploads/covers/" + uniqueName

		os.MkdirAll("uploads/covers", os.ModePerm)
		dst, err := os.Create(coverPath)
		if err == nil {
			defer dst.Close()
			io.Copy(dst, coverFile)
		}
	} else {
		coverPath = "uploads/covers/default_cover.jpg"
	}

	// --- 3. BERSIHKAN DATA SESUAI TIPE ---
	// Jika Ebook, lokasi & stok tidak relevan (set default/kosong)
	if bookType == "Ebook" {
		location = "-"
		stockMax = 0
		fineAmount = 0
	}

	// Insert DB
	query := `INSERT INTO books 
        (title, author, year, genre, category, type, location, stockMax, fineAmount, description, coverFile, ebookFile)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = db.Exec(query, title, author, year, genre, category, bookType, location, stockMax, fineAmount, description, coverPath, ebookPath)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(JSONResponse{false, "Database error: " + err.Error()})
		return
	}

	json.NewEncoder(w).Encode(JSONResponse{true, "Buku berhasil ditambahkan!"})
}
func randomBooksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Query mengambil 5 buku acak dari MySQL
	// Pastikan kolom description ada, jika di DB namanya 'description' kita ambil sebagai synopsis
	rows, err := db.Query(`
		SELECT id, title, author, description, coverFile 
		FROM books 
		ORDER BY RAND() 
		LIMIT 5
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var booksList []map[string]interface{}
	for rows.Next() {
		var id int
		var title, author, description, coverFile sql.NullString

		if err := rows.Scan(&id, &title, &author, &description, &coverFile); err != nil {
			continue
		}

		booksList = append(booksList, map[string]interface{}{
			"id":       id,
			"title":    title.String,
			"author":   author.String,
			"synopsis": description.String, // Mapping description DB ke key synopsis buat JS
			"cover":    coverFile.String,
		})
	}

	json.NewEncoder(w).Encode(booksList)
}

// Handler untuk daftar buku dengan optional search query
// Handler untuk daftar buku dengan optional search query
// Handler untuk daftar buku dengan optional search query
func listBooksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// 1. Ambil Parameter
	idParam := r.URL.Query().Get("id") // <--- PENTING: Tangkap ID
	search := r.URL.Query().Get("search")
	bookType := r.URL.Query().Get("type")
	category := r.URL.Query().Get("category")
	genres := r.URL.Query()["genre"]

	var rows *sql.Rows
	var err error

	// Query Dasar
	baseQuery := `
        SELECT id, title, author, year, genre, category, type, stockMax, fineAmount, description, coverFile, location, ebookFile
        FROM books
    `
	var conditions []string
	var args []interface{}

	// ========================================================
	// LOGIKA KHUSUS: JIKA ADA ID, ABAIKAN PAGINATION & FILTER LAIN
	// ========================================================
	if idParam != "" {
		conditions = append(conditions, "id = ?")
		args = append(args, idParam)

		// Langsung gabungkan WHERE tanpa Limit/Offset
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")

	} else {
		// ========================================================
		// LOGIKA NORMAL (LIST / SEARCH)
		// ========================================================

		// 1. Filter Search (Judul/Penulis)
		if search != "" {
			conditions = append(conditions, `(LOWER(title) LIKE LOWER(?) OR LOWER(author) LIKE LOWER(?))`)
			likeSearch := "%" + search + "%"
			args = append(args, likeSearch, likeSearch)
		}

		// 2. Filter Tipe
		if bookType != "" {
			if bookType == "Fisik & Ebook" {
				conditions = append(conditions, "type = ?")
				args = append(args, "Fisik & Ebook")
			} else if bookType == "Buku Fisik" {
				conditions = append(conditions, "(type = ? OR type = 'Fisik & Ebook')")
				args = append(args, "Buku Fisik")
			} else if bookType == "Ebook" {
				conditions = append(conditions, "(type = ? OR type = 'Fisik & Ebook')")
				args = append(args, "Ebook")
			} else {
				conditions = append(conditions, "type = ?")
				args = append(args, bookType)
			}
		}

		// 3. Filter Kategori
		if category != "" {
			conditions = append(conditions, "category = ?")
			args = append(args, category)
		}

		// 4. Filter Genre
		if len(genres) > 0 {
			for _, g := range genres {
				if g != "" {
					conditions = append(conditions, "LOWER(genre) LIKE LOWER(?)")
					args = append(args, "%"+g+"%")
				}
			}
		}

		// Gabungkan WHERE conditions
		if len(conditions) > 0 {
			baseQuery += " WHERE " + strings.Join(conditions, " AND ")
		}

		// --- PAGINATION (Hanya berlaku jika TIDAK mencari ID spesifik) ---
		pageStr := r.URL.Query().Get("page")
		limitStr := r.URL.Query().Get("limit")

		page, _ := strconv.Atoi(pageStr)
		if page < 1 {
			page = 1
		}

		limit, _ := strconv.Atoi(limitStr)
		if limit < 1 {
			limit = 10
		}

		offset := (page - 1) * limit

		// Tambahkan ORDER BY dan LIMIT
		baseQuery += " ORDER BY id DESC LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
	}

	// Eksekusi Query
	rows, err = db.Query(baseQuery, args...)
	if err != nil {
		log.Println("Query error:", err)
		http.Error(w, "Gagal mengambil data buku", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Mapping Data
	var booksList []map[string]interface{}
	for rows.Next() {
		var id int
		var year, stockMax, fineAmount sql.NullInt64
		var title, author, genreDB, categoryDB, tipe, description, coverFile, location, ebookFileDB sql.NullString

		if err := rows.Scan(&id, &title, &author, &year, &genreDB, &categoryDB, &tipe, &stockMax, &fineAmount, &description, &coverFile, &location, &ebookFileDB); err != nil {
			log.Println("Scan error:", err)
			continue
		}

		booksList = append(booksList, map[string]interface{}{
			"id":          id,
			"title":       title.String,
			"author":      author.String,
			"year":        int(year.Int64),
			"genre":       genreDB.String,
			"category":    categoryDB.String,
			"type":        tipe.String,
			"stock":       int(stockMax.Int64),
			"fineAmount":  int(fineAmount.Int64),
			"description": description.String,
			"coverFile":   coverFile.String,
			"location":    location.String,
			"ebookFile":   ebookFileDB.String,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(booksList)
}

// Handler untuk mengambil buku terpopuler (Bookmark + Transaksi + History Ebook)
func popularBooksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Query menghitung skor
	// Score = Jumlah Bookmark + Jumlah Transaksi (Pinjam) + Jumlah History (Baca)
	query := `
		SELECT 
			b.id, b.title, b.author, b.coverFile,
			(
				(SELECT COUNT(*) FROM bookmarks WHERE bookId = b.id) +
				(SELECT COUNT(*) FROM transactions WHERE book_id = b.id) +
				(SELECT COUNT(*) FROM ebook_history WHERE bookId = b.id)
			) AS popularity_score
		FROM books b
		ORDER BY popularity_score DESC, b.id DESC
		LIMIT 10
	`

	rows, err := db.Query(query)
	if err != nil {
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var popularBooks []map[string]interface{}
	for rows.Next() {
		var id int
		var title, author, coverFile sql.NullString
		var score int

		if err := rows.Scan(&id, &title, &author, &coverFile, &score); err != nil {
			continue
		}

		popularBooks = append(popularBooks, map[string]interface{}{
			"id":        id,
			"title":     title.String,
			"author":    author.String,
			"coverFile": coverFile.String,
			"score":     score, // Dikirim ke frontend jika ingin ditampilkan
		})
	}

	json.NewEncoder(w).Encode(popularBooks)
}
func bukaBukuAdminHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, ok := sessions[cookie.Value]
	if !ok || user.Role != "admin" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if user.ProfilePicture == "" {
		user.ProfilePicture = "uploads/users/default_user.png"
	}

	id := r.URL.Query().Get("id")

	data := struct {
		User   User
		BookID string
	}{
		User:   user,
		BookID: id,
	}

	renderTemplate(w, "buka_buku_admin.html", data)
}

// Handler untuk admin menambahkan anggota
func adminTambahAnggotaHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	fullname := r.FormValue("fullname")
	alamat := r.FormValue("alamat")
	phone := r.FormValue("nohp")
	email := r.FormValue("email")
	username := r.FormValue("username")
	password := r.FormValue("password")
	role := r.FormValue("role")

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Gagal mengolah password", http.StatusInternalServerError)
		return
	}

	// Handle file upload
	file, header, err := r.FormFile("profile_photo")
	profileFileName := "uploads/users/default_user.png" // default lengkap path
	if err == nil && header.Size > 0 {
		defer file.Close()
		// Tambahkan timestamp untuk unik
		profileFileName = fmt.Sprintf("uploads/users/%d_%s", time.Now().UnixNano(), header.Filename)
		f, err := os.Create(profileFileName)
		if err != nil {
			http.Error(w, "Gagal menyimpan foto profil", http.StatusInternalServerError)
			return
		}
		defer f.Close()
		if _, err := io.Copy(f, file); err != nil {
			http.Error(w, "Gagal menyalin file foto", http.StatusInternalServerError)
			return
		}
	}

	// Insert ke DB
	res, err := db.Exec(`
		INSERT INTO users (fullname, alamat, phone, email, username, password, role, verified, profile_picture)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		fullname, alamat, phone, email, username, passwordHash, role, true, profileFileName,
	)
	if err != nil {
		http.Error(w, "Gagal menambahkan anggota: "+err.Error(), http.StatusInternalServerError)
		return
	}

	lastID, _ := res.LastInsertId()
	log.Printf("User berhasil disimpan dengan ID: %d", lastID)

	// Response JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Anggota berhasil ditambahkan",
	})
}



func deleteBookByIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ambil ID dari URL: /books/1
	id := strings.TrimPrefix(r.URL.Path, "/books/")
	if id == "" {
		http.Error(w, "Missing book ID", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("DELETE FROM books WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Gagal menghapus buku dari database", http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Buku tidak ditemukan", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}

// Handle update book

func updateBookHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Gagal baca form"})
		return
	}

	// Ambil Data
	id := r.FormValue("id")
	title := r.FormValue("title")
	author := r.FormValue("author")
	year := r.FormValue("year")
	genre := r.FormValue("genre")
	category := r.FormValue("category")
	bookType := r.FormValue("type")
	description := r.FormValue("description")
	location := r.FormValue("location")
	stock, _ := strconv.Atoi(r.FormValue("stock"))
	fineAmount, _ := strconv.ParseFloat(r.FormValue("fineAmount"), 64)

	// --- 1. LOGIKA COVER (UNIQUE NAME) ---
	coverFile, headerCover, err := r.FormFile("cover")
	coverPath := ""
	if err == nil {
		defer coverFile.Close()
		ext := strings.ToLower(filepath.Ext(headerCover.Filename))
		uniqueName := fmt.Sprintf("cover_%d%s", time.Now().UnixNano(), ext)
		coverPath = "uploads/covers/" + uniqueName

		os.MkdirAll("uploads/covers", os.ModePerm)
		f, err := os.Create(coverPath)
		if err == nil {
			defer f.Close()
			io.Copy(f, coverFile)
		}
	}

	// --- 2. LOGIKA EBOOK (VALIDASI & UNIQUE NAME) ---
	ebookFile, headerEbook, err := r.FormFile("ebook")
	ebookPath := ""

	// Jika user mengunggah file baru
	if err == nil {
		defer ebookFile.Close()
		ext := strings.ToLower(filepath.Ext(headerEbook.Filename))

		// Cek PDF
		if ext != ".pdf" {
			json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Ganti file dengan format PDF!"})
			return
		}

		uniqueName := fmt.Sprintf("ebook_%d%s", time.Now().UnixNano(), ext)
		ebookPath = "uploads/ebooks/" + uniqueName

		os.MkdirAll("uploads/ebooks", os.ModePerm)
		f, err := os.Create(ebookPath)
		if err == nil {
			defer f.Close()
			io.Copy(f, ebookFile)
		}
	}

	// --- 3. BERSIHKAN DATA DI DATABASE SESUAI PERGANTIAN TIPE ---

	// Query Builder Sederhana
	query := `UPDATE books SET title=?, author=?, year=?, genre=?, category=?, type=?, description=?, fineAmount=?`
	args := []interface{}{title, author, year, genre, category, bookType, description, fineAmount}

	// A. Logika Kolom Location & Stock
	if bookType == "Ebook" {
		// Jika jadi Ebook: Hapus Lokasi & Stock
		query += `, location='', stockMax=0`
	} else {
		// Jika Fisik / Fisik & Ebook: Update Lokasi & Stock
		query += `, location=?, stockMax=?`
		args = append(args, location, stock)
	}

	// B. Logika Kolom EbookFile (Hapus jika jadi Buku Fisik)
	if bookType == "Buku Fisik" {
		// Hapus path ebook dari DB
		query += `, ebookFile=''`
	} else {
		// Jika tipe Ebook/Gabungan DAN ada upload baru -> Update path
		if ebookPath != "" {
			query += `, ebookFile=?`
			args = append(args, ebookPath)
		}
		// Jika tidak upload baru, biarkan file lama (tidak update kolom ebookFile)
	}

	// C. Logika Cover (Selalu update jika ada upload baru)
	if coverPath != "" {
		query += `, coverFile=?`
		args = append(args, coverPath)
	}

	query += ` WHERE id=?`
	args = append(args, id)

	// Eksekusi
	_, err = db.Exec(query, args...)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "DB Error: " + err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Buku berhasil diperbarui"})
}

// Handler untuk buka_buku_member.html
func bukaBukuMemberHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Default User sebagai "Guest"
	user := User{
		ID:             0,
		Fullname:       "Pengunjung",
		Username:       "Guest",
		Role:           "guest",
		ProfilePicture: "uploads/users/default_user.png",
	}

	// 2. Cek Cookie Session (Jika ada, timpa data Guest dengan data Member)
	cookie, err := r.Cookie("session_id")
	if err == nil {
		if u, ok := sessions[cookie.Value]; ok {
			// Opsional: Pastikan role member/admin sesuai kebutuhan
			user = u
		}
	}

	// Pastikan path gambar valid
	if user.ProfilePicture == "" {
		user.ProfilePicture = "uploads/users/default_user.png"
	} else if !strings.HasPrefix(user.ProfilePicture, "data:") && !strings.HasPrefix(user.ProfilePicture, "uploads/") {
		user.ProfilePicture = "uploads/" + user.ProfilePicture
	}

	// 3. Ambil ID Buku
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID buku tidak ditemukan", http.StatusBadRequest)
		return
	}

	data := struct {
		User   User
		BookID string
	}{
		User:   user,
		BookID: id,
	}

	renderTemplate(w, "buka_buku_member.html", data)
}

// 1. Handler Halaman Baca Buku (PDF Reader)
func bacaBukuPageHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	if user.ID == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	bookID := r.URL.Query().Get("id")
	if bookID == "" {
		http.Error(w, "Book ID required", http.StatusBadRequest)
		return
	}

	// Ambil detail buku (terutama path ebookFile)
	var book Book
	var ebookFile sql.NullString
	err := db.QueryRow("SELECT id, title, ebookFile FROM books WHERE id = ?", bookID).Scan(&book.ID, &book.Title, &ebookFile)
	if err != nil {
		http.Error(w, "Buku tidak ditemukan", http.StatusNotFound)
		return
	}

	data := struct {
		User      User
		BookID    int
		Title     string
		EbookFile string
	}{
		User:      user,
		BookID:    book.ID,
		Title:     book.Title,
		EbookFile: ebookFile.String,
	}

	renderTemplate(w, "baca_buku.html", data)
}

// 2. API Handler: History List & Delete
func ebookHistoryAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	user := getCurrentUser(r)
	if user.ID == 0 {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// GET: Ambil daftar history user
	if r.Method == http.MethodGet {
		rows, err := db.Query(`
			SELECT h.id, h.bookId, b.title, b.coverFile, h.lastPage, h.dateLastRead
			FROM ebook_history h
			JOIN books b ON h.bookId = b.id
			WHERE h.userId = ?
			ORDER BY h.dateLastRead DESC
		`, user.ID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
			return
		}
		defer rows.Close()

		var history []EbookHistoryItem
		for rows.Next() {
			var item EbookHistoryItem
			var dateRaw time.Time
			var cover sql.NullString
			if err := rows.Scan(&item.ID, &item.BookID, &item.Title, &cover, &item.LastPage, &dateRaw); err != nil {
				continue
			}
			item.CoverFile = cover.String
			item.DateLastRead = dateRaw.Format("2006-01-02 15:04")
			history = append(history, item)
		}
		json.NewEncoder(w).Encode(history)
		return
	}

	// DELETE: Hapus SATU item history berdasarkan ID history
	if r.Method == http.MethodDelete {
		idStr := r.URL.Query().Get("id")
		if idStr == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// Pastikan hanya bisa hapus punya sendiri
		res, err := db.Exec("DELETE FROM ebook_history WHERE id = ? AND userId = ?", idStr, user.ID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		rowsAffected, _ := res.RowsAffected()
		if rowsAffected == 0 {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(Response{Success: false, Message: "History tidak ditemukan"})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Message: "History berhasil dihapus"})
		return
	}
}

// 3. API Handler: Save & Get Progress
func ebookProgressAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	user := getCurrentUser(r)
	if user.ID == 0 {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// POST: Simpan Progress
	if r.Method == http.MethodPost {
		var req EbookProgressRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// Insert or Update (Upsert)
		_, err := db.Exec(`
			INSERT INTO ebook_history (userId, bookId, lastPage, dateLastRead)
			VALUES (?, ?, ?, NOW())
			ON DUPLICATE KEY UPDATE lastPage = ?, dateLastRead = NOW()
		`, user.ID, req.BookID, req.Page, req.Page)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
			return
		}
		json.NewEncoder(w).Encode(Response{Success: true, Message: "Progress saved"})
		return
	}

	// GET: Ambil halaman terakhir (untuk resume)
	if r.Method == http.MethodGet {
		bookId := r.URL.Query().Get("bookId")
		var lastPage int
		err := db.QueryRow("SELECT lastPage FROM ebook_history WHERE userId = ? AND bookId = ?", user.ID, bookId).Scan(&lastPage)
		if err != nil {
			lastPage = 1 // Default halaman 1
		}
		json.NewEncoder(w).Encode(map[string]int{"page": lastPage})
		return
	}
}

// reset passwprd
func profileResetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, ok := sessions[cookie.Value]
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	tmpl, err := template.ParseFiles("templates/reset_password_profile_admin.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	data := struct {
		Message string
	}{}

	if r.Method == http.MethodPost {
		oldPassword := r.FormValue("old_password")
		newPassword := r.FormValue("new_password")
		confirmPassword := r.FormValue("confirm_password")

		if newPassword != confirmPassword {
			data.Message = "Password baru dan konfirmasi tidak sama"
		} else {
			// ambil password hash dari DB
			var dbPassword string
			err := db.QueryRow("SELECT password FROM users WHERE id=?", user.ID).Scan(&dbPassword)
			if err != nil {
				data.Message = "Gagal mengambil data pengguna"
			} else {
				// verifikasi password lama
				err := bcrypt.CompareHashAndPassword([]byte(dbPassword), []byte(oldPassword))
				if err != nil {
					data.Message = "Password lama salah"
				} else {
					// update password baru
					hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
					_, err := db.Exec("UPDATE users SET password=? WHERE id=?", hashedPassword, user.ID)
					if err != nil {
						data.Message = "Gagal mengubah password"
					} else {
						data.Message = "Password berhasil diubah"
					}
				}
			}
		}
	}

	tmpl.Execute(w, data)
}

func profileEditPhotoHandler(w http.ResponseWriter, r *http.Request) {
    cookie, err := r.Cookie("session_id")
    if err != nil {
        http.Error(w, "Session tidak valid", http.StatusUnauthorized)
        return
    }

    user, ok := sessions[cookie.Value]
    if !ok {
        http.Error(w, "Session tidak valid", http.StatusUnauthorized)
        return
    }

    if r.Method == http.MethodPost {
        file, header, err := r.FormFile("profile_photo")
        if err != nil {
            http.Error(w, "Gagal mengunggah file", http.StatusBadRequest)
            return
        }
        defer file.Close()

        // Buat folder uploads jika belum ada
        os.MkdirAll("uploads/users", os.ModePerm)
        filename := fmt.Sprintf("uploads/users/%d_%s", user.ID, header.Filename)

        out, err := os.Create(filename)
        if err != nil {
            http.Error(w, "Gagal menyimpan file", http.StatusInternalServerError)
            return
        }
        defer out.Close()

        _, err = io.Copy(out, file)
        if err != nil {
            http.Error(w, "Gagal menyimpan file", http.StatusInternalServerError)
            return
        }

        // Update database
        _, err = db.Exec("UPDATE users SET profile_picture=? WHERE id=?", filename, user.ID)
        if err != nil {
            http.Error(w, "Gagal memperbarui data pengguna", http.StatusInternalServerError)
            return
        }

        // Update session supaya template membaca foto terbaru
        user.ProfilePicture = filename
        sessions[cookie.Value] = user

        // Kirim respons sukses
        w.Write([]byte("success"))
        return
    }

    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
}


// Anggota
func getCurrentUser(r *http.Request) User {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return User{} // jika tidak ada session, return user kosong
	}

	user, ok := sessions[cookie.Value]
	if !ok {
		return User{}
	}

	return user
}

// Render halaman manajemen anggota (data anggota diambil via JS fetch /api/members)
func reloadTemplates() error {
	var err error
	templates, err = template.ParseGlob("templates/*.html")
	return err
}

func manajemenAnggotaHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ambil user dari session
	user := getCurrentUser(r)

	// 🔒 PROTEKSI HALAMAN: Hanya Admin yang boleh masuk
	if user.Role != "admin" {
		http.Redirect(w, r, "/member", http.StatusSeeOther)
		return
	}

	// reload template tiap request
	if err := reloadTemplates(); err != nil {
		http.Error(w, "Gagal memuat template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Hanya passing data admin yang login
	data := map[string]interface{}{
		"User": user,
	}

	renderTemplate(w, "manajemen_anggota.html", data)
}

func apiMembersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")

	var rows *sql.Rows
	var err error

	query := `SELECT id, fullname, username, email, role, profile_picture, is_blacklisted FROM users`

	if search != "" {
		query += ` WHERE username LIKE ? OR fullname LIKE ?`
		rows, err = db.Query(query, "%"+search+"%", "%"+search+"%")
	} else {
		rows, err = db.Query(query)
	}

	if err != nil {
		http.Error(w, "Gagal mengambil data user: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var members []User
	for rows.Next() {
		var u User
		var profilePicture sql.NullString

		// Set default dulu
		u.ProfilePicture = "users/default_user.png"

		if err := rows.Scan(&u.ID, &u.Fullname, &u.Username, &u.Email, &u.Role, &profilePicture, &u.IsBlacklisted); err != nil {
			log.Println("Scan error:", err)
			continue
		}

		// Override default jika kolom tidak NULL dan tidak kosong
		if profilePicture.Valid && profilePicture.String != "" {
			u.ProfilePicture = profilePicture.String
		}

		members = append(members, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(members)
}


// Update role anggota
func apiUpdateRoleHandler(w http.ResponseWriter, r *http.Request, id int) {
	var body struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if body.Role == "" {
		http.Error(w, "Role cannot be empty", http.StatusBadRequest)
		return
	}

	_, err := db.Exec("UPDATE users SET role=? WHERE id=?", body.Role, id)
	if err != nil {
		http.Error(w, "DB update error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
func apiBlacklistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse JSON Body
	var req struct {
		UserID int    `json:"user_id"`
		Action string `json:"action"` // "blacklist" atau "restore"
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Ambil data user untuk email
	var email, fullname string
	err := db.QueryRow("SELECT email, fullname FROM users WHERE id = ?", req.UserID).Scan(&email, &fullname)
	if err != nil {
		http.Error(w, "User tidak ditemukan", http.StatusNotFound)
		return
	}

	if req.Action == "blacklist" {
		// Set is_blacklisted = 1
		_, err = db.Exec("UPDATE users SET is_blacklisted = 1 WHERE id = ?", req.UserID)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		// Kirim Email Notifikasi
		go sendBlacklistEmail(email, fullname, req.Reason) // Jalankan di background (goroutine)

	} else if req.Action == "restore" {
		// Set is_blacklisted = 0
		_, err = db.Exec("UPDATE users SET is_blacklisted = 0 WHERE id = ?", req.UserID)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		// ✅ TAMBAHAN: Kirim Email Notifikasi Restore
		go sendRestoreEmail(email, fullname)
	} else {
		http.Error(w, "Invalid action", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}
func sendBlacklistEmail(to, fullname, reason string) {
	from := "archelscuritypw@gmail.com"
	password := "hxrhxlezkjpakllz" // Pastikan app password valid
	smtpHost := "smtp.gmail.com"
	smtpPort := "465"

	subject := "PEMBERITAHUAN: Akun Libra Anda Di-Blacklist"
	body := fmt.Sprintf(`Halo %s,

Kami ingin memberitahukan bahwa akun perpustakaan (Libra) Anda telah kami non-aktifkan (Blacklist) dengan alasan sebagai berikut:

"%s"

Akibatnya, Anda tidak dapat login atau melakukan peminjaman buku.
Jika Anda merasa ini adalah kesalahan atau ingin mengajukan banding, harap segera temui pengelola perpustakaan di kantor administrasi.

Terima kasih,
Tim Admin Libra`, fullname, reason)

	msg := "From: " + from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n\r\n" +
		body

	// TLS config
	tlsconfig := &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         smtpHost,
	}

	conn, err := tls.Dial("tcp", smtpHost+":"+smtpPort, tlsconfig)
	if err != nil {
		log.Println("Email Error (Dial):", err)
		return
	}

	c, err := smtp.NewClient(conn, smtpHost)
	if err != nil {
		log.Println("Email Error (NewClient):", err)
		return
	}

	if err = c.Auth(smtp.PlainAuth("", from, password, smtpHost)); err != nil {
		log.Println("Email Error (Auth):", err)
		return
	}

	if err = c.Mail(from); err != nil {
		log.Println("Email Error (Mail):", err)
		return
	}
	if err = c.Rcpt(to); err != nil {
		log.Println("Email Error (Rcpt):", err)
		return
	}

	w, err := c.Data()
	if err != nil {
		log.Println("Email Error (Data):", err)
		return
	}

	_, err = w.Write([]byte(msg))
	if err != nil {
		log.Println("Email Error (Write):", err)
		return
	}

	err = w.Close()
	if err != nil {
		log.Println("Email Error (Close):", err)
		return
	}
	c.Quit()
	log.Println("✅ Email blacklist terkirim ke:", to)
}

// Fungsi Kirim Email Pemulihan (Restore)
func sendRestoreEmail(to, fullname string) {
	from := "archelscuritypw@gmail.com"
	password := "hxrhxlezkjpakllz" // Pastikan app password valid
	smtpHost := "smtp.gmail.com"
	smtpPort := "465"

	subject := "PEMBERITAHUAN: Akun Libra Anda Telah Dipulihkan"
	body := fmt.Sprintf(`Halo %s,

Kabar baik! Akun perpustakaan (Libra) Anda telah kami pulihkan (Un-blacklist).

Sekarang Anda sudah bisa Login kembali dan melakukan peminjaman buku seperti biasa.
Harap patuhi aturan perpustakaan agar akun Anda tetap aman.

Selamat membaca kembali!

Terima kasih,
Tim Admin Libra`, fullname)

	msg := "From: " + from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n\r\n" +
		body

	// Konfigurasi SMTP (Sama seperti fungsi blacklist)
	tlsconfig := &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         smtpHost,
	}

	conn, err := tls.Dial("tcp", smtpHost+":"+smtpPort, tlsconfig)
	if err != nil {
		log.Println("Email Restore Error (Dial):", err)
		return
	}

	c, err := smtp.NewClient(conn, smtpHost)
	if err != nil {
		log.Println("Email Restore Error (NewClient):", err)
		return
	}

	if err = c.Auth(smtp.PlainAuth("", from, password, smtpHost)); err != nil {
		log.Println("Email Restore Error (Auth):", err)
		return
	}

	if err = c.Mail(from); err != nil {
		log.Println("Email Restore Error (Mail):", err)
		return
	}
	if err = c.Rcpt(to); err != nil {
		log.Println("Email Restore Error (Rcpt):", err)
		return
	}

	w, err := c.Data()
	if err != nil {
		log.Println("Email Restore Error (Data):", err)
		return
	}

	_, err = w.Write([]byte(msg))
	if err != nil {
		log.Println("Email Restore Error (Write):", err)
		return
	}

	err = w.Close()
	if err != nil {
		log.Println("Email Restore Error (Close):", err)
		return
	}
	c.Quit()
	log.Println("✅ Email pemulihan terkirim ke:", to)
}

// --- Handler Delete User ---
func apiDeleteUserHandler(w http.ResponseWriter, r *http.Request, id int) {
    // Pastikan method DELETE
    if r.Method != http.MethodDelete {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    // Hapus user dari DB
    res, err := db.Exec("DELETE FROM users WHERE id=?", id)
    if err != nil {
        http.Error(w, "DB delete error", http.StatusInternalServerError)
        return
    }

    rowsAffected, err := res.RowsAffected()
    if err != nil {
        http.Error(w, "Failed to check rows affected", http.StatusInternalServerError)
        return
    }

    if rowsAffected == 0 {
        http.Error(w, "User not found", http.StatusNotFound)
        return
    }

    // Set header JSON
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)

    // Encode JSON response
    err = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
    if err != nil {
        // Kalau JSON gagal encode
        http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
        return
    }
}


func pengajuanPinjamHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ambil cookie session
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Ambil user dari sessions
	user, ok := sessions[cookie.Value]
	if !ok || user.Role != "member" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Pastikan profile picture default jika kosong
	if user.ProfilePicture == "" {
		user.ProfilePicture = "uploads/users/default_user.png"
	} else if !strings.HasPrefix(user.ProfilePicture, "data:") && !strings.HasPrefix(user.ProfilePicture, "uploads/") {
		user.ProfilePicture = "uploads/" + user.ProfilePicture
	}

	// Kirim data ke template
	data := struct {
		User  User
		Title string
	}{
		User:  user,
		Title: "Pengajuan Pinjam Buku",
	}

	renderTemplate(w, "pengajuan_pinjam.html", data)
}

func manajemenPengajuanHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 🔹 Update fineTotal otomatis sebelum render dashboard
	if err := updateFineTotals(); err != nil {
		log.Println("Gagal update fine totals:", err)
		// tetap lanjut render template walaupun update gagal
	}

	// Ambil cookie session
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Ambil user dari sessions
	user, ok := sessions[cookie.Value]
	if !ok || user.Role != "admin" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Pastikan profile picture default jika kosong
	if user.ProfilePicture == "" {
		user.ProfilePicture = "uploads/users/default_user.png"
	} else if !strings.HasPrefix(user.ProfilePicture, "data:") && !strings.HasPrefix(user.ProfilePicture, "uploads/") {
		user.ProfilePicture = "uploads/" + user.ProfilePicture
	}

	// Kirim data ke template
	data := struct {
		User  User
		Title string
	}{
		User:  user,
		Title: "Pengajuan Pinjam Buku",
	}

	renderTemplate(w, "manajemen_pengajuan.html", data)
}

// Handler pinjam buku
func handleBorrowBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Method not allowed",
		})
		return
	}

	// Ambil session
	cookie, err := r.Cookie("session_id")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "User belum login",
		})
		return
	}

	user, ok := sessions[cookie.Value]
	if !ok || user.Role != "member" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Session tidak valid atau bukan member",
		})
		return
	}

	// Pastikan foto profil ada
	if user.ProfilePicture == "" {
		user.ProfilePicture = "uploads/users/default_user.png"
	} else if !strings.HasPrefix(user.ProfilePicture, "data:") && !strings.HasPrefix(user.ProfilePicture, "uploads/") {
		user.ProfilePicture = "uploads/" + user.ProfilePicture
	}

	// Ambil request body
	var req struct {
		BookID int `json:"book_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Request tidak valid",
		})
		return
	}

	// Mulai transaksi
	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Cek apakah user sudah pernah mengajukan buku ini
	var exists int
	err = tx.QueryRow(`SELECT COUNT(*) FROM transactions 
        WHERE book_id = ? AND user_id = ? AND status = 'diajukan'`,
		req.BookID, user.ID).Scan(&exists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if exists > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Anda sudah pernah mengajukan buku ini. Tunggu persetujuan admin.",
			"profile": user.ProfilePicture,
		})
		return
	}

	// Ambil stokMax buku
	var stockMax int
	var title string
	err = tx.QueryRow("SELECT title, stockMax FROM books WHERE id = ?", req.BookID).Scan(&title, &stockMax)
	if err != nil {
		if err == sql.ErrNoRows {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"message": "Buku tidak ditemukan",
				"profile": user.ProfilePicture,
			})
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if stockMax <= 0 {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Stok buku habis",
			"profile": user.ProfilePicture,
		})
		return
	}

	// Kurangi stokMax
	_, err = tx.Exec("UPDATE books SET stockMax = stockMax - 1 WHERE id = ?", req.BookID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Masukkan record peminjaman dengan status 'diajukan'
	_, err = tx.Exec(`INSERT INTO transactions 
        (book_id, user_id, status, dateRequested) 
        VALUES (?, ?, 'diajukan', NOW())`,
		req.BookID, user.ID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Commit transaksi
	err = tx.Commit()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Response sukses dengan data profil user
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Pengajuan buku berhasil dibuat. Tunggu persetujuan admin.",
		"user":    user.Fullname,
		"profile": user.ProfilePicture,
		"stock":   stockMax - 1,
		"title":   title,
	})
}

func cancelBorrowHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "User belum login", http.StatusUnauthorized)
		return
	}

	user, ok := sessions[cookie.Value]
	if !ok || user.Role != "member" {
		http.Error(w, "Session tidak valid atau bukan member", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		http.Error(w, "ID tidak ditemukan", http.StatusBadRequest)
		return
	}
	id, _ := strconv.Atoi(parts[4])

	// Mulai transaksi
	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Ambil book_id
	var bookID int
	err = tx.QueryRow("SELECT book_id FROM transactions WHERE id=? AND user_id=? AND status='DIAJUKAN'", id, user.ID).Scan(&bookID)
	if err != nil {
		http.Error(w, "Transaksi tidak ditemukan atau tidak bisa dibatalkan", http.StatusNotFound)
		return
	}

	// Update status jadi DIBATALKAN
	_, err = tx.Exec("UPDATE transactions SET status='DIBATALKAN' WHERE id=?", id)
	if err != nil {
		http.Error(w, "Gagal update status", http.StatusInternalServerError)
		return
	}

	// Tambah kembali stok buku
	_, err = tx.Exec("UPDATE books SET stockMax = stockMax + 1 WHERE id=?", bookID)
	if err != nil {
		http.Error(w, "Gagal rollback stok buku", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Peminjaman dibatalkan, stok buku dikembalikan",
	})
}

// [UPDATE] riwayatPinjamHandler di main.go
func riwayatPinjamHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "User belum login", http.StatusUnauthorized)
		return
	}

	user, ok := sessions[cookie.Value]
	if !ok {
		http.Error(w, "Session tidak valid", http.StatusUnauthorized)
		return
	}

	// 🔹 Hitung denda dulu sebelum fetch agar data fresh
	if err := updateFineTotals(); err != nil {
		log.Println("Gagal update fine totals:", err)
	}

	// Query select lengkap termasuk kode buku & historinya
	rows, err := db.Query(`
        SELECT 
            t.id, 
            b.title AS bookTitle, 
            b.coverFile, 
            t.status, 
            t.dateRequested, 
            t.dateApproved, 
            t.dateBorrowed, 
            t.dateDue, 
            t.dateReturned,
            t.dateRejected, 
            t.dateCanceled, 
            t.dateLost, 
            t.fineTotal,
            t.book_code,
            t.book_code_history
        FROM transactions t
        JOIN books b ON t.book_id = b.id
        WHERE t.user_id = ?
        ORDER BY t.dateRequested DESC
    `, user.ID)

	if err != nil {
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var history []map[string]interface{}
	for rows.Next() {
		var id int
		var bookTitle, coverFile, status string
		var dateRequested string
		var dateApproved, dateBorrowed, dateDue, dateReturned, dateRejected, dateCanceled, dateLost sql.NullString
		var fineTotal float64
		var bookCode, bookCodeHistory sql.NullString

		if err := rows.Scan(&id, &bookTitle, &coverFile, &status, &dateRequested,
			&dateApproved, &dateBorrowed, &dateDue, &dateReturned,
			&dateRejected, &dateCanceled, &dateLost,
			&fineTotal, &bookCode, &bookCodeHistory); err != nil {
			log.Println("Scan error:", err)
			continue
		}

		entry := map[string]interface{}{
			"id":            id,
			"bookTitle":     bookTitle,
			"coverFile":     coverFile,
			"status":        status,
			"dateRequested": dateRequested,
			"fineTotal":     fineTotal,
			
		}

		// Masukkan tanggal jika valid
		if dateApproved.Valid {
			entry["dateApproved"] = dateApproved.String
		}
		if dateBorrowed.Valid {
			entry["dateBorrowed"] = dateBorrowed.String
		}
		if dateDue.Valid {
			entry["dateDue"] = dateDue.String
		}
		if dateReturned.Valid {
			entry["dateReturned"] = dateReturned.String
		}
		if dateRejected.Valid {
			entry["dateRejected"] = dateRejected.String
		}
		if dateCanceled.Valid {
			entry["dateCanceled"] = dateCanceled.String
		}
		if dateLost.Valid {
			entry["dateLost"] = dateLost.String
		}

		// Tambahkan kode buku
		if bookCode.Valid {
			entry["bookCode"] = bookCode.String
		} else {
			entry["bookCode"] = nil
		}

		// Tambahkan histori kode buku sebagai array
		if bookCodeHistory.Valid {
			entry["bookCodeHistory"] = strings.Split(bookCodeHistory.String, ",")
		} else {
			entry["bookCodeHistory"] = []string{}
		}

		history = append(history, entry)
	}

	json.NewEncoder(w).Encode(history)
}


// Handler untuk mengambil semua riwayat pinjam admin
func adminListTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	// 1. VALIDASI SESSION
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Unauthorized: No session", http.StatusUnauthorized)
		return
	}

	user, ok := sessions[cookie.Value]
	if !ok || user.Role != "admin" {
		http.Error(w, "Unauthorized: Invalid session or not admin", http.StatusUnauthorized)
		return
	}

	// 2. LOGIKA UTAMA
	if err := updateFineTotals(); err != nil {
		log.Println("Gagal update fine totals:", err)
	}

	// Query Data Transaksi Lengkap (termasuk histori kode buku)
	rows, err := db.Query(`
        SELECT 
            t.id, 
            b.title AS bookTitle, 
            b.coverFile,
            b.fineAmount AS bookPrice,  
            t.status,
            t.dateRequested,
            t.dateApproved,
            t.dateBorrowed,
            t.dateDue,
            t.dateReturned,
            t.dateRejected,
            t.dateCanceled,
            t.dateLost,
            t.fineTotal,
            t.finePerDay,
            t.book_code,
            t.book_code_history,
            u.username AS userName
        FROM transactions t
        JOIN books b ON t.book_id = b.id
        JOIN users u ON t.user_id = u.id
        ORDER BY t.dateRequested DESC
    `)

	if err != nil {
		log.Println("ERR select transactions:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var transactions []map[string]interface{}

	for rows.Next() {
		var (
			id            int
			bookTitle     string
			coverFile     string
			bookPrice     float64
			status        string
			dateRequested string
			dateApproved, dateBorrowed, dateDue, dateReturned, dateRejected, dateCanceled, dateLost sql.NullString
			fineTotal   float64
			finePerDay  float64
			bookCode    sql.NullString
			bookCodeHistory sql.NullString
			userName    string
		)

		if err := rows.Scan(&id, &bookTitle, &coverFile, &bookPrice, &status, &dateRequested,
			&dateApproved, &dateBorrowed, &dateDue, &dateReturned,
			&dateRejected, &dateCanceled, &dateLost,
			&fineTotal, &finePerDay, &bookCode, &bookCodeHistory, &userName); err != nil {
			log.Println("ERR scan transaction:", err)
			continue
		}

		entry := map[string]interface{}{
			"id":            id,
			"bookTitle":     bookTitle,
			"coverFile":     coverFile,
			"bookPrice":     bookPrice,
			"status":        status,
			"dateRequested": dateRequested,
			"fineTotal":     fineTotal,
			"finePerDay":    finePerDay,
			"userName":      userName,
		}

		if dateApproved.Valid {
			entry["dateApproved"] = dateApproved.String
		}
		if dateBorrowed.Valid {
			entry["dateBorrowed"] = dateBorrowed.String
		}
		if dateDue.Valid {
			entry["dateDue"] = dateDue.String
		}
		if dateReturned.Valid {
			entry["dateReturned"] = dateReturned.String
		}
		if dateRejected.Valid {
			entry["dateRejected"] = dateRejected.String
		}
		if dateCanceled.Valid {
			entry["dateCanceled"] = dateCanceled.String
		}
		if dateLost.Valid {
			entry["dateLost"] = dateLost.String
		}

		if bookCode.Valid {
			entry["bookCode"] = bookCode.String
		} else {
			entry["bookCode"] = nil
		}

		// Tambahkan histori kode buku
		if bookCodeHistory.Valid {
			// Bisa dikembalikan sebagai array
			entry["bookCodeHistory"] = strings.Split(bookCodeHistory.String, ",")
		} else {
			entry["bookCodeHistory"] = []string{}
		}

		transactions = append(transactions, entry)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}

// [UPDATE] Fungsi Hitung Denda (Logic: 10rb Awal + 5rb/Hari)
func updateFineTotals() error {
	// Logic: Jika terlambat > 0 hari:
	// Denda = 10.000 + (Hari_Terlambat * 5.000)
	// Jika tidak terlambat = 0

	// Query untuk Update DIPINJAM (Realtime)
	// TIMESTAMPDIFF(DAY, dateDue, NOW()) menghitung selisih hari.
	// Kita gunakan CASE WHEN untuk cek apakah lewat due date
	_, err := db.Exec(`
        UPDATE transactions
        SET fineTotal = CASE 
            WHEN NOW() > dateDue THEN 
                10000 + (TIMESTAMPDIFF(DAY, dateDue, NOW()) * 5000)
            ELSE 0 
        END
        WHERE status = 'DIPINJAM' AND dateDue IS NOT NULL
    `)

	if err != nil {
		return err
	}

	// Query untuk Update DIKEMBALIKAN (Fixing denda saat kembali, jika admin lupa)
	// Menggunakan dateReturned sebagai patokan
	_, err = db.Exec(`
        UPDATE transactions
        SET fineTotal = CASE 
            WHEN dateReturned > dateDue THEN 
                10000 + (TIMESTAMPDIFF(DAY, dateDue, dateReturned) * 5000)
            ELSE 0 
        END
        WHERE status = 'DIKEMBALIKAN' AND dateDue IS NOT NULL AND dateReturned IS NOT NULL
    `)

	return err
}

// Ebook Bookmarks & Kritik Saran
func ebookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ambil cookie session
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Ambil user dari sessions
	user, ok := sessions[cookie.Value]
	if !ok || user.Role != "member" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Pastikan profile picture default jika kosong
	if user.ProfilePicture == "" {
		user.ProfilePicture = "uploads/users/default_user.png"
	} else if !strings.HasPrefix(user.ProfilePicture, "data:") && !strings.HasPrefix(user.ProfilePicture, "uploads/") {
		user.ProfilePicture = "uploads/" + user.ProfilePicture
	}

	// Kirim data ke template
	data := struct {
		User  User
		Title string
	}{
		User:  user,
		Title: "Pengajuan Pinjam Buku",
	}

	renderTemplate(w, "ebook.html", data)
}

// Ambil userId dari session
func getUserIdFromSession(r *http.Request) (int, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, err
	}

	user, ok := sessions[cookie.Value]
	if !ok {
		return 0, fmt.Errorf("session tidak valid")
	}

	return user.ID, nil
}

func bookmarkPageHandler(w http.ResponseWriter, r *http.Request) {
	// Ambil cookie session
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Ambil user dari sessions
	user, ok := sessions[cookie.Value]
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Pastikan profile picture default jika kosong
	if user.ProfilePicture == "" {
		user.ProfilePicture = "uploads/users/default_user.png"
	} else if !strings.HasPrefix(user.ProfilePicture, "data:") && !strings.HasPrefix(user.ProfilePicture, "uploads/") {
		user.ProfilePicture = "uploads/" + user.ProfilePicture
	}

	// Data tambahan untuk template
	data := struct {
		User  User
		Title string
	}{
		User:  user,
		Title: "Bookmark Buku",
	}

	// Render template HTML
	renderTemplate(w, "bookmark.html", data)
}

// Handler tambah databases bookmark
func bookmarkHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userId, err := getUserIdFromSession(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(Response{Success: false, Message: "User belum login"})
		return
	}

	switch r.Method {
	case http.MethodPost:
		var bm Bookmark
		if err := json.NewDecoder(r.Body).Decode(&bm); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Message: "Body invalid"})
			return
		}

		_, err := db.Exec("INSERT INTO bookmarks (userId, bookId) VALUES (?, ?)", userId, bm.BookId)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Message: "Bookmark berhasil ditambahkan"})

	case http.MethodDelete:
		var bm Bookmark
		if err := json.NewDecoder(r.Body).Decode(&bm); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{Success: false, Message: "Body invalid"})
			return
		}

		_, err := db.Exec("DELETE FROM bookmarks WHERE userId=? AND bookId=?", userId, bm.BookId)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
			return
		}

		json.NewEncoder(w).Encode(Response{Success: true, Message: "Bookmark berhasil dihapus"})

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(Response{Success: false, Message: "Method tidak diizinkan"})
	}
}

func checkBookmarkHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userId, err := getUserIdFromSession(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(Response{Success: false, Message: "User belum login"})
		return
	}

	bookIdStr := r.URL.Query().Get("bookId")
	bookId, _ := strconv.Atoi(bookIdStr)

	var exists int
	err = db.QueryRow("SELECT COUNT(*) FROM bookmarks WHERE userId=? AND bookId=?", userId, bookId).Scan(&exists)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{"bookmarked": exists > 0})
}

func getBookmarksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userId, err := getUserIdFromSession(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(Response{Success: false, Message: "User belum login"})
		return
	}

	// QUERY: Mengambil semua kolom persis seperti listBooksHandler
	query := `
        SELECT 
            b.id, b.title, b.author, b.year, b.genre, b.category, b.type, 
            b.stockMax, b.fineAmount, b.description, b.coverFile, b.location, b.ebookFile
        FROM bookmarks bm
        JOIN books b ON bm.bookId = b.id
        WHERE bm.userId = ?`

	rows, err := db.Query(query, userId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Message: err.Error()})
		return
	}
	defer rows.Close()

	// Slice of Maps (Sama persis formatnya dengan listBooksHandler)
	var booksList []map[string]interface{}

	for rows.Next() {
		var id int
		var year, stockMax, fineAmount sql.NullInt64
		var title, author, genre, category, tipe, description, coverFile, location, ebookFile sql.NullString

		// Scan menggunakan sql.Null types untuk keamanan data kosong
		if err := rows.Scan(&id, &title, &author, &year, &genre, &category, &tipe,
			&stockMax, &fineAmount, &description, &coverFile, &location, &ebookFile); err != nil {
			log.Println("Scan error in bookmarks:", err)
			continue
		}

		// Mapping ke JSON
		booksList = append(booksList, map[string]interface{}{
			"id":          id,
			"title":       title.String,
			"author":      author.String,
			"year":        int(year.Int64),
			"genre":       genre.String,
			"category":    category.String,
			"type":        tipe.String,
			"stock":       int(stockMax.Int64),
			"fineAmount":  int(fineAmount.Int64),
			"description": description.String,
			"coverFile":   coverFile.String,
			"location":    location.String,
			"ebookFile":   ebookFile.String,
		})
	}

	json.NewEncoder(w).Encode(booksList)
}
