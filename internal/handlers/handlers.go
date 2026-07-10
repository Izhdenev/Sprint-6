package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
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

	originalText := inputString

	result, err := service.DetectAndConvert(inputString)
	if err != nil {
		log.Printf("[ERROR] DetectAndConvert failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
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
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Не удалось подготовить папку для файлов"})
		return
	}
	outputFilename := fmt.Sprintf("%s%s", timestamp, ext)

	wd, _ := os.Getwd()
	log.Printf("DEBUG: working dir = %s, output path = %s", wd, outputFilename)

	outFile, err := os.Create(filepath.Join(outputDir, outputFilename))
	if err != nil {
		log.Printf("Ошибка создания выходного файла: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Ошибка создания файла результата"})
		return
	}
	defer outFile.Close()

	if _, err := outFile.Write([]byte(result)); err != nil {
		log.Printf("Ошибка записи в выходной файл: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Ошибка записи файла результата"})
		return
	}

	response := struct {
		Original string `json:"original"`
		Result   string `json:"result"`
	}{
		Original: originalText,
		Result:   result,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Ошибка кодирования JSON ответа: %v", err)
	}
}
