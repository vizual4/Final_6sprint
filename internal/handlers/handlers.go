package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func FirstHandler(res http.ResponseWriter, req *http.Request) {
	http.ServeFile(res, req, "index.html")
}

func SecondHandler(res http.ResponseWriter, req *http.Request) {
	err := req.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(res, "Parse error", http.StatusBadRequest)
	}

	file, header, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
	}

	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	convert, err := service.ParseCode(string(data))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	fileName := time.Now().UTC().Format("02-01-06_15-04-05")
	extFile := filepath.Ext(header.Filename)

	dst, err := os.Create(fileName + extFile)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	defer dst.Close()

	_, err = dst.Write([]byte(convert))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	res.Write([]byte(convert))
}
