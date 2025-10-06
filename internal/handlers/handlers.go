package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func GetHandler(res http.ResponseWriter, req *http.Request) {
	//Проверка метода
	if req.Method != http.MethodGet {
		http.Error(res, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	//Чтение данных из index.html
	data, err := os.ReadFile(`C:\Users\viach\Dev\go1fl-sprint6-final-tpl\index.html`)
	if err != nil {
		http.Error(res, "file not found", http.StatusInternalServerError)
		return
	}

	//Установка хэдэра
	res.Header().Set("Content-Type", "text/html")

	//Вывод данных
	res.Write(data)
}

func UploadHandler(res http.ResponseWriter, req *http.Request) {
	//Проверка метода
	if req.Method != http.MethodPost {
		http.Error(res, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	//Парсинг формы
	if err := req.ParseMultipartForm(10 << 20); err != nil {
		http.Error(res, "file too large", http.StatusRequestEntityTooLarge)
		return
	}
	//Получение файла из формы
	file, header, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "error receiving file", http.StatusInternalServerError)
		return
	}

	//Закрытие файла
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, "failed to read file", http.StatusInternalServerError)
		return
	}

	//Конвертация из текса в азюуку Морзе и наоборот
	convertedData, err := service.MorseRevert(string(data))
	if err != nil {
		http.Error(res, "convertation failed", http.StatusInternalServerError)
		return
	}

	//Генерация имени нового файла
	curTime := time.Now().UTC().Format("2006-01-02_15-04-05")
	fileExt := filepath.Ext(header.Filename)
	outFilename := fmt.Sprintf("converted_%s%s", curTime, fileExt)

	//Создание папки для файлов если ее нет
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		http.Error(res, "failed to create upload directory", http.StatusInternalServerError)
		return
	}

	//Создание нового файла в указанной директории
	outFile, err := os.Create(filepath.Join(uploadDir, outFilename))
	if err != nil {
		http.Error(res, "failed to create output file", http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	//Запись конвертированных данных в созданный файл
	_, err = outFile.Write([]byte(convertedData))
	if err != nil {
		http.Error(res, "failed to write to output file", http.StatusInternalServerError)
		return
	}

	//Возврат данных из сервера
	res.Header().Set("Content-type", "text/plain; charset=utf-8")
	res.Write([]byte(convertedData))

}
