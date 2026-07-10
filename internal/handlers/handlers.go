package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service" // замените на реальный путь к вашему пакету service
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data, err := os.ReadFile("index.html")
	if err != nil {
		log.Printf("Ошибка чтения index.html: %v", err)
		http.Error(w, "Не удалось прочитать файл index.html", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	const maxMemory = 32 << 20 // 32 MB
	if err := r.ParseMultipartForm(maxMemory); err != nil {
		log.Printf("Ошибка ParseMultipartForm: %v", err)
		http.Error(w, "Ошибка парсинга формы", http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		log.Printf("Ошибка получения файла из формы: %v", err)

		if r.MultipartForm != nil && len(r.MultipartForm.File) > 0 {
			for k := range r.MultipartForm.File {
				log.Printf("В форме найдено поле с файлом: %q (мы искали 'myFile')", k)
			}
		} else {
			log.Println("В форме вообще нет файлов (MultipartForm пуст)")
		}

		http.Error(w, "Файл не найден в форме. Проверьте name=\"myFile\" и enctype=\"multipart/form-data\".", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Ошибка чтения файла: %v", err)
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}

	inputString := string(data)

	result, err := service.DetectAndConvert(inputString)
	if err != nil {
		log.Printf("[ERROR] DetectAndConvert failed: %v", err)
		http.Error(w, "Ошибка конвертации: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("[DEBUG] Результат конвертации: %q (длина=%d)", result, len(result))

	if len(result) == 0 {
		log.Println("[WARN] Результат пустой — возможно, нет поддерживаемых символов")

	}

	timestamp := time.Now().UTC().Format("20060102_150405")
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}

	outputDir := "./uploads"
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		log.Printf("MkdirAll error: %v", err)
		http.Error(w, "Не удалось подготовить папку для файлов", http.StatusInternalServerError)
		return
	}
	outputFilename := fmt.Sprintf("%s%s", timestamp, ext)

	wd, _ := os.Getwd()
	log.Printf("DEBUG: working dir = %s, output path = %s", wd, outputFilename)

	outFile, err := os.Create(outputFilename)
	if err != nil {
		log.Printf("Ошибка создания выходного файла: %v", err)
		http.Error(w, "Ошибка создания файла результата", http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	if _, err := outFile.Write([]byte(result)); err != nil {
		log.Printf("Ошибка записи в выходной файл: %v", err)
		http.Error(w, "Ошибка записи файла результата", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "Конвертация выполнена успешно.\nРезультат сохранён в файле: %s\n\nКонвертированная строка:\n%s", outputFilename, result)
}
