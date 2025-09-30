package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

type User struct {
	username string
	password string
	role     string
	nama     string
	nip_nim  string
	email    string
}

type Question struct {
	soal         string
	kunciJawaban string
}

type Content struct {
	id         string
	tipeKonten string
	namaKonten string
	questions  []Question
	deadline   time.Time
}

type Submission struct {
	contentID    string
	mahasiswaNIM string
	jawaban      []string
	nilai        float64
	waktuSubmit  time.Time
	status       string
}

type ForumPost struct {
	id       string
	question string
	author   string
	answers  []ForumAnswer
}

type ForumAnswer struct {
	answer string
	author string // Nama penjawab
}

// Global variables
var users []User
var contents []Content
var submissions []Submission
var forumPosts []ForumPost

func main() {
	initializeData()

	for {
		clearScreen()
		fmt.Println("=== SISTEM E-LEARNING ===")
		fmt.Println("1. LOGIN MAHASISWA")
		fmt.Println("2. LOGIN DOSEN")
		fmt.Println("3. REGISTER MAHASISWA")
		fmt.Println("4. REGISTER DOSEN")
		fmt.Println("5. KELUAR")

		choice := getInput("PILIH MENU : ")

		switch choice {
		case "1":
			loginMahasiswa()
		case "2":
			loginDosen()
		case "3":
			registerMahasiswa()
		case "4":
			registerDosen()
		case "5":
			fmt.Println("TERIMA KASIH!")
			return
		default:
			fmt.Println("MENU TIDAK VALID!")
		}
	}
}

func initializeData() {
	// Sample users
	users = append(users, User{
		username: "dosen1",
		password: "pass123",
		role:     "dosen",
		nama:     "Dr. John Doe",
		nip_nim:  "198501012010121001",
		email:    "john.doe@univ.ac.id",
	})
	users = append(users, User{
		username: "mhs1",
		password: "pass123",
		role:     "mahasiswa",
		nama:     "Jane Smith",
		nip_nim:  "12345",
		email:    "jane.smith@student.univ.ac.id",
	})

	// Sample content with questions
	questions := []Question{
		{"Apa itu Go?", "Go adalah bahasa pemrograman"},
		{"Apa yang dimaksud dengan goroutine?", "Goroutine adalah unit ringan untuk menjalankan fungsi"},
		{"Sebutkan fitur utama Go!", "Kompilasi cepat, garbage collection, dan concurrency"},
		{"Apa itu channel dalam Go?", "Channel adalah cara untuk berkomunikasi antar goroutine"},
		{"Jelaskan tentang package dalam Go!", "Package adalah kumpulan dari file Go yang memiliki fungsi terkait"},
	}

	contents = append(contents, Content{
		id:         "C001",
		tipeKonten: "Tugas",
		namaKonten: "Tugas 1 Algoritma Pemrograman",
		questions:  questions,
		deadline:   time.Now().Add(24 * time.Hour),
	})

	quizQuestions := []Question{
		{"Apa itu variabel?", "Variabel adalah tempat menyimpan data"},
		{"Apa itu fungsi?", "Fungsi adalah blok kode yang dapat dipanggil"},
		{"Sebutkan tipe data dasar di Go!", "int, float, string, bool"},
		{"Apa itu slice?", "Slice adalah representasi dinamis dari array"},
		{"Jelaskan tentang map!", "Map adalah koleksi pasangan kunci-nilai"},
		{"Apa itu struct?", "Struct adalah tipe data yang dapat menyimpan beberapa nilai"},
		{"Sebutkan perbedaan antara array dan slice!", "Array memiliki ukuran tetap, sedangkan slice dinamis"},
		{"Apa itu interface?", "Interface adalah kumpulan metode yang harus diimplementasikan"},
		{"Jelaskan tentang error handling di Go!", "Error handling dilakukan dengan mengembalikan nilai error"},
		{"Apa itu defer?", "Defer digunakan untuk mengeksekusi fungsi setelah fungsi yang memanggilnya selesai"},
	}

	contents = append(contents, Content{
		id:         "C002",
		tipeKonten: "Kuiz",
		namaKonten: "Kuiz 1 Pemrograman Go",
		questions:  quizQuestions,
		deadline:   time.Now().Add(48 * time.Hour),
	})

	// Sample forum post
	forumPosts = append(forumPosts, ForumPost{
		id:       "F001",
		question: "Bagaimana cara menginstall Go?",
		author:   "Dr. Cait Kenan",
		answers:  []ForumAnswer{},
	})
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func getInput(prompt string) string {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func waitForEnter() {
	fmt.Println("================================= ")
	fmt.Print("\nTEKAN ENTER UNTUK MELANJUTKAN . . . ")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func loginMahasiswa() {
	username := getInput("USERNAME : ")
	password := getInput("PASSWORD : ")
	for _, user := range users {
		if user.username == username && user.password == password && user.role == "mahasiswa" {
			fmt.Println("\nLOGIN BERHASIL SEBAGAI MAHASISWA!")
			waitForEnter()
			menuMahasiswa(user.nip_nim, username)
			return
		}
	}
	fmt.Println("\nLOGIN GAGAL! UUSERNAME ATAU PASSWORD SALAH.")
	waitForEnter()
}

func loginDosen() {
	username := getInput("USERNAME : ")
	password := getInput("PASSWORD : ")
	for _, user := range users {
		if user.username == username && user.password == password && user.role == "dosen" {
			fmt.Println("LOGIN BERHASIL SEBAGAI DOSEN!")
			menuDosen(user.nama)
			return
		}
	}
	fmt.Println("\nLOGIN GAGAL! UUSERNAME ATAU PASSWORD SALAH.")
	waitForEnter()
}

func registerMahasiswa() {
	username := getInput("USERNAME : ")
	password := getInput("PASSWORD : ")
	nama := getInput("NAMA : ")
	nip_nim := getInput("NIM : ")
	email := getInput("EMAIL : ")
	users = append(users, User{username: username, password: password, role: "mahasiswa", nama: nama, nip_nim: nip_nim, email: email})
	fmt.Println("REGISTRASI MAHASISWA BERHASIL!")
}

func registerDosen() {
	username := getInput("USERNAME : ")
	password := getInput("PASSWORD : ")
	nama := getInput("NAMA : ")
	nip_nim := getInput("NIP : ")
	email := getInput("EMAIL : ")
	users = append(users, User{username: username, password: password, role: "dosen", nama: nama, nip_nim: nip_nim, email: email})
	fmt.Println("REGISTRASI DOSEN BERHASIL!")
}

func menuMahasiswa(nim string, username string) {
	for {
		clearScreen()
		fmt.Println("=== MENU MAHASISWA ===")
		fmt.Println("1. LIHAT KONTEN")
		fmt.Println("2. KERJAKAN KUIS/TUGAS")
		fmt.Println("3. LIHAT FORUM")
		fmt.Println("4. TAMBAH KOMENTAR DI FORUM")
		fmt.Println("5. LOGOUT ")
		choice := getInput("PILIH MENU : ")
		switch choice {
		case "1":
			fmt.Println("=== SEMUA KONTEN ===")
			viewAllContent(nim)
			waitForEnter()
		case "2":
			viewAllContent(nim)
			fmt.Println()
			contentID := getInput("Masukkan Content ID : ")
			nilai := kerjakanKonten(contentID, nim)
			if nilai >= 0 {
				fmt.Printf("\nTugas selesai! Nilai Anda : %.2f\n", nilai)
			}

			waitForEnter()
		case "3":
			viewForum()
		case "4":
			addCommentToForum(username)
		case "5":
			return
		default:
			fmt.Println("PILIHAN TIDAK VALID!")
		}
	}
}

func menuDosen(username string) {
	for {
		clearScreen()
		fmt.Println("=== MENU DOSEN ===")
		fmt.Println("1. TAMBAH KONTEN")
		fmt.Println("2. EDIT KONTEN")
		fmt.Println("3. HAPUS KONTEN")
		fmt.Println("4. TAMBAH FORUM")
		fmt.Println("5. EDIT FORUM")
		fmt.Println("6. HAPUS FORUM")
		fmt.Println("7. LIHAT KONTEN")
		fmt.Println("8. LIHAT FORUM")
		fmt.Println("9. LIHAT NILAI MAHASISWA")
		fmt.Println("10. LOGOUT")
		choice := getInput("PILIH MENU : ")
		switch choice {
		case "1":
			addContent()
		case "2":
			updateContent()
		case "3":
			deleteContent()
		case "4":
			addForum(username)
		case "5":
			updateForum()
		case "6":
			deleteForum()
		case "7":
			viewAllContentDosen()
		case "8":
			viewForum()
		case "9":
			viewStudentScores()
		case "10":
			return
		default:
			fmt.Println("PILIHAN TIDAK VALID!")
		}
	}
}

func viewAllContent(mahasiswaNIM string) {
	selectionSortByDeadline()

	for _, content := range contents {
		status := "Belum Dikerjakan"
		for _, submission := range submissions {
			if submission.contentID == content.id && submission.mahasiswaNIM == mahasiswaNIM {
				if submission.status == "Sudah Dikerjakan" {
					status = submission.status
				}
				break
			}
		}
		fmt.Printf("ID : %s [%s]\n", content.id, content.namaKonten)
		fmt.Printf("\tTIPE : %s, STATUS : %s, DEADLINE : %s\n", content.tipeKonten, status, content.deadline.Format("02 Jan 2006 15:04"))
	}
}

func viewAllContentDosen() {
	fmt.Println("=== SEMUA KONTEN ===")
	selectionSortByDeadline()

	for _, content := range contents {
		fmt.Printf("ID : %s [%s]\n", content.id, content.namaKonten)
		fmt.Printf("\tTIPE : %s, DEADLINE : %s\n", content.tipeKonten, content.deadline.Format("02 Jan 2006 15:04"))
	}
	waitForEnter()
}

func selectionSortByDeadline() {
	for i := 0; i < len(contents); i++ {
		minIndex := i
		for j := i + 1; j < len(contents); j++ {
			if contents[j].deadline.Before(contents[minIndex].deadline) {
				minIndex = j
			}
		}
		if minIndex != i {
			contents[i], contents[minIndex] = contents[minIndex], contents[i]
		}
	}
}

func addContent() {
	id := getInput("Masukkan ID Konten : ")
	if binarySearchContentID(id) {
		fmt.Println("Konten dengan ID tersebut sudah ada!")
		return
	}
	tipe := getInput("Masukkan Tipe Konten (Tugas/Kuiz): ")
	if tipe != "tugas" && tipe != "kuiz" && tipe != "Tugas" && tipe != "Kuiz" {
		tipe = "Tugas"
	} else if tipe == "tugas" {
		tipe = "Tugas"
	} else if tipe == "kuiz" {
		tipe = "Kuiz"
	}
	nama := getInput("Masukkan Nama Konten: ")
	deadlineStr := getInput("Masukkan Deadline (dd-mm-yyyy hh:mm): ")
	deadline, _ := time.Parse("02-01-2006 15:04", deadlineStr)
	questions := []Question{}
	for {
		soal := getInput("Masukkan Soal (kosongkan untuk selesai): ")
		if soal == "" {
			break
		}
		kunci := getInput("Masukkan Kunci Jawaban: ")
		questions = append(questions, Question{soal: soal, kunciJawaban: kunci})
	}
	contents = append(contents, Content{
		id:         id,
		tipeKonten: tipe,
		namaKonten: nama,
		questions:  questions,
		deadline:   deadline,
	})
	sort.Slice(contents, func(i, j int) bool {
		return contents[i].id < contents[j].id
	})
	fmt.Println("\nKonten berhasil ditambahkan!")
	waitForEnter()
}

func binarySearchContentID(id string) bool {
	left, right := 0, len(contents)-1
	for left <= right {
		mid := left + (right-left)/2
		if contents[mid].id == id {
			return true
		} else if contents[mid].id < id {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return false
}

func updateContent() {
	id := getInput("Masukkan ID Konten yang ingin diperbarui: ")

	// Cari indeks konten dengan binary search
	index := binarySearchEditContentID(id)
	if index == -1 {
		fmt.Println("\nKonten dengan ID tersebut tidak ditemukan!")
		waitForEnter()
		return
	}

	// Tampilkan data lama
	fmt.Println("Data lama:")
	fmt.Printf("ID: %s\n", contents[index].id)
	fmt.Printf("Tipe: %s\n", contents[index].tipeKonten)
	fmt.Printf("Nama: %s\n", contents[index].namaKonten)
	fmt.Printf("Deadline: %s\n", contents[index].deadline.Format("02-01-2006 15:04"))
	fmt.Printf("Jumlah Soal: %d\n", len(contents[index].questions))

	// Perbarui data
	tipe := getInput("\nMasukkan tipe konten baru (kosongkan jika tidak diubah): ")
	if tipe != "" {
		if tipe == "Tugas" || tipe == "Kuiz" {
			contents[index].tipeKonten = tipe
		} else {
			fmt.Println("Tipe tidak valid, tetap menggunakan tipe lama.")
		}
	}

	nama := getInput("Masukkan nama konten baru (kosongkan jika tidak diubah): ")
	if nama != "" {
		contents[index].namaKonten = nama
	}

	deadlineStr := getInput("Masukkan deadline baru (dd-mm-yyyy hh:mm, kosongkan jika tidak diubah): ")
	if deadlineStr != "" {
		deadline, err := time.Parse("02-01-2006 15:04", deadlineStr)
		if err == nil {
			contents[index].deadline = deadline
		} else {
			fmt.Println("Format deadline tidak valid, tetap menggunakan deadline lama.")
		}
	}

	updateQuestions := getInput("Apakah Anda ingin memperbarui soal? (y/n): ")
	if updateQuestions == "y" || updateQuestions == "Y" {
		questions := []Question{}
		for {
			soal := getInput("Masukkan soal baru (kosongkan untuk selesai): ")
			if soal == "" {
				break
			}
			kunci := getInput("Masukkan kunci jawaban baru: ")
			questions = append(questions, Question{soal: soal, kunciJawaban: kunci})
		}
		contents[index].questions = questions
	}

	fmt.Println("\nKonten berhasil diperbarui!")
	waitForEnter()
}

func binarySearchEditContentID(id string) int {
	low := 0
	high := len(contents) - 1

	for low <= high {
		mid := (low + high) / 2
		if contents[mid].id == id {
			return mid // ID ditemukan
		} else if contents[mid].id < id {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return -1 // ID tidak ditemukan
}

func deleteContent() {
	id := getInput("Masukkan ID Konten yang ingin dihapus: ")
	index := sequentialSearchContentID(id)
	if index == -1 {
		fmt.Println("Konten dengan ID tersebut tidak ditemukan.")
		return
	}
	contents = append(contents[:index], contents[index+1:]...)
	fmt.Println("\nKonten berhasil dihapus!")
	waitForEnter()
}

func sequentialSearchContentID(id string) int {
	for i, content := range contents {
		if content.id == id {
			return i
		}
	}
	return -1
}

func kerjakanKonten(contentID string, mahasiswaNIM string) float64 {
	for _, submission := range submissions {
		if submission.contentID == contentID && submission.mahasiswaNIM == mahasiswaNIM {
			if submission.status == "Sudah Dikerjakan" {
				fmt.Println("Anda sudah mengerjakan konten ini dan tidak dapat mengerjakannya lagi.")
				return -1
			}
		}
	}

	for _, content := range contents {
		if content.id == contentID {
			clearScreen()
			fmt.Printf("=== Mengerjakan %s: %s ===\n", content.tipeKonten, content.namaKonten)
			jawaban := []string{}
			for i, question := range content.questions {
				fmt.Printf("%d. %s\n", i+1, question.soal)
				jawaban = append(jawaban, getInput("Jawaban Anda: "))
			}
			return submitTugas(contentID, mahasiswaNIM, jawaban)
		}
	}
	fmt.Println("Konten dengan ID tersebut tidak ditemukan.")
	return 0
}

func submitTugas(contentID string, mahasiswaNIM string, jawaban []string) float64 {
	submission := Submission{
		contentID:    contentID,
		mahasiswaNIM: mahasiswaNIM,
		jawaban:      jawaban,
		waktuSubmit:  time.Now(),
		status:       "Sudah Dikerjakan",
	}
	submission.nilai = autoGrade(contentID, jawaban)
	submissions = append(submissions, submission)
	return submission.nilai
}

func autoGrade(contentID string, jawaban []string) float64 {
	var totalScore float64
	var totalQuestions int
	for _, content := range contents {
		if content.id == contentID {
			totalQuestions = len(content.questions)
			for j, question := range content.questions {
				if j < len(jawaban) && strings.EqualFold(jawaban[j], question.kunciJawaban) {
					totalScore++
				}
			}
		}
	}
	if totalQuestions > 0 {
		return 100 * (totalScore / float64(totalQuestions))
	}
	return 0
}

func viewStudentScores() {
	fmt.Println("=== Nilai Mahasiswa ===")
	contentName := getInput("Masukkan Nama Konten untuk mencari nilai (kosongkan untuk melihat semua): ")
	var found bool
	var scores []Submission

	for _, submission := range submissions {
		if contentName == "" {
			scores = append(scores, submission)
		} else {
			for _, content := range contents {
				if content.namaKonten == contentName && content.id == submission.contentID {
					scores = append(scores, submission)
					found = true
				}
			}
		}
	}

	if contentName != "" && !found {
		fmt.Println("Tidak ada nilai ditemukan untuk konten dengan nama tersebut.")
	}
	order := getInput("Pilih urutan (1: Ascending, 2: Descending): ")
	if order == "1" {
		insertionSort(scores, true)
	} else if order == "2" {
		insertionSort(scores, false)
	} else {
		fmt.Println("Pilihan tidak valid, menampilkan tanpa urutan.")
	}

	for _, submission := range scores {
		fmt.Printf("Mahasiswa NIM: %s, ID Konten: %s, Nilai: %.2f\n", submission.mahasiswaNIM, submission.contentID, submission.nilai)
	}
	waitForEnter()
}

func insertionSort(submissions []Submission, ascending bool) {
	for i := 1; i < len(submissions); i++ {
		key := submissions[i]
		j := i - 1
		if ascending {
			for j >= 0 && submissions[j].nilai > key.nilai {
				submissions[j+1] = submissions[j]
				j--
			}
		} else {
			for j >= 0 && submissions[j].nilai < key.nilai {
				submissions[j+1] = submissions[j]
				j--
			}
		}
		submissions[j+1] = key
	}
}

func viewForum() {
	fmt.Println("=== Forum ===")
	for _, forum := range forumPosts {
		fmt.Printf("ID: %s, Pertanyaan: %s, Oleh: %s\n", forum.id, forum.question, forum.author)
		for _, answer := range forum.answers {
			fmt.Printf("\t%s: %s\n", answer.author, answer.answer)
		}
	}
	waitForEnter()
}

func addForum(username string) {
	id := fmt.Sprintf("F%03d", len(forumPosts)+1)
	question := getInput("Masukkan Pertanyaan: ")
	forumPosts = append(forumPosts, ForumPost{
		id:       id,
		question: question,
		author:   username,
		answers:  []ForumAnswer{},
	})
	fmt.Println("\nForum berhasil ditambahkan!")
	waitForEnter()
}

func updateForum() {
	id := getInput("Masukkan ID Forum yang ingin diperbarui: ")

	index := binarySearchForumID(id)
	if index == -1 {
		fmt.Println("\nForum dengan ID tersebut tidak ditemukan!")
		waitForEnter()
		return
	}

	title := getInput("Masukkan Pertanyaan baru (kosongkan jika tidak diubah): ")
	if title != "" {
		forumPosts[index].question = title
	}

	fmt.Println("\nForum berhasil diperbarui!")
	waitForEnter()
}

func binarySearchForumID(id string) int {
	low := 0
	high := len(forumPosts) - 1

	for low <= high {
		mid := (low + high) / 2
		if forumPosts[mid].id == id {
			return mid // ID ditemukan
		} else if forumPosts[mid].id < id {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return -1 // ID tidak ditemukan
}

func deleteForum() {
	id := getInput("Masukkan ID Forum yang ingin dihapus: ")

	// Cari forum berdasarkan ID
	index := -1
	for i, forum := range forumPosts {
		if forum.id == id {
			index = i
			break
		}
	}

	if index == -1 {
		fmt.Println("Forum dengan ID tersebut tidak ditemukan!")
		return
	}

	// Konfirmasi penghapusan
	confirm := getInput("Apakah Anda yakin ingin menghapus forum ini? (y/n): ")
	if confirm != "y" && confirm != "Y" {
		fmt.Println("Penghapusan dibatalkan.")
		return
	}

	// Hapus forum
	forumPosts = append(forumPosts[:index], forumPosts[index+1:]...)
	fmt.Println("\nForum berhasil dihapus!")
	waitForEnter()
}

func addCommentToForum(username string) {
	fmt.Println("=== Tambah Komentar di Forum ===")
	for _, forum := range forumPosts {
		fmt.Printf("ID: %s, Pertanyaan: %s, Oleh: %s\n", forum.id, forum.question, forum.author)
	}
	forumID := getInput("Masukkan ID Forum: ")
	for i, forum := range forumPosts {
		if forum.id == forumID {
			answer := getInput("Masukkan Komentar Anda: ")
			forumPosts[i].answers = append(forumPosts[i].answers, ForumAnswer{
				answer: answer,
				author: username,
			})
			fmt.Println("\nKomentar berhasil ditambahkan!")
			waitForEnter()
			return
		}
	}
	fmt.Println("Forum dengan ID tersebut tidak ditemukan.")
	waitForEnter()
}
