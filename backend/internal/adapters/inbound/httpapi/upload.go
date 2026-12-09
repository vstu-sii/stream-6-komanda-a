package httpapi

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"

	"sii.local/announcement/internal/usecase/eventflow"
)

const maxImageBytes = 4 << 20

func validText(text string) bool {
	return strings.TrimSpace(text) != "" && len(text) <= 32<<10 && utf8.ValidString(text)
}

func (a api) create(w http.ResponseWriter, r *http.Request) {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "multipart/form-data" {
		writeError(w, 415, "Ожидается форма с текстом и обложкой")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxImageBytes+(128<<10))
	if err := r.ParseMultipartForm(maxImageBytes + (128 << 10)); err != nil {
		bodyError(w, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	texts := r.MultipartForm.Value["text"]
	files := r.MultipartForm.File["image"]
	if len(texts) != 1 || !validText(texts[0]) || len(files) != 1 {
		writeError(w, 400, "Нужны один исходный текст до 32 КиБ и одна обложка")
		return
	}
	if files[0].Size > maxImageBytes {
		writeError(w, 413, "Обложка должна быть не больше 4 МиБ")
		return
	}
	file, err := files[0].Open()
	if err != nil {
		fail(w, err)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
	if err != nil {
		fail(w, err)
		return
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") || config.Width < 1 || config.Height < 1 || int64(config.Width)*int64(config.Height) > 8_000_000 {
		writeError(w, 422, "Нужна читаемая обложка PNG или JPEG размером до 8 мегапикселей")
		return
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		writeError(w, 422, "Не удалось прочитать изображение целиком")
		return
	}
	view, token, err := a.service.Create(r.Context(), texts[0], data, "image/"+format)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 201, struct {
		eventflow.View
		EditToken string `json:"editToken"`
	}{view, token})
}
