package main

import (
	"crypto/rand"
	"io"
	"net/http"
	"os"
	"path"
	"regexp"
	"strings"
)

const maxImageSize = 8 << 20

var uploadName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,150}\.(png|jpe?g|webp|gif|avif)$`)

var imageTypes = map[string]string{
	"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp",
	"image/gif": ".gif", "image/avif": ".avif",
}

func (app *App) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImageSize+64<<10)
	defer r.Body.Close()
	form, err := r.MultipartReader()
	if err != nil {
		writeError(w, problem{http.StatusBadRequest, "Choose an image to upload"})
		return
	}
	part, err := form.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		writeError(w, problem{http.StatusBadRequest, "Choose an image to upload"})
		return
	}
	defer part.Close()
	data, err := io.ReadAll(io.LimitReader(part, maxImageSize+1))
	if err != nil || len(data) > maxImageSize {
		writeError(w, problem{http.StatusRequestEntityTooLarge, "Choose an image smaller than 8 MiB"})
		return
	}
	contentType := http.DetectContentType(data)
	if len(data) >= 16 && string(data[4:8]) == "ftyp" && (string(data[8:12]) == "avif" || string(data[8:12]) == "avis") {
		contentType = "image/avif"
	}
	extension, ok := imageTypes[contentType]
	if !ok {
		writeError(w, problem{http.StatusUnsupportedMediaType, "Choose a PNG, JPEG, WebP, GIF or AVIF image"})
		return
	}
	name := rand.Text() + extension
	file, err := app.uploads.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		writeError(w, err)
		return
	}
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		app.uploads.Remove(name)
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"path": "/uploads/" + name})
}

func (app *App) image(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !uploadName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	file, err := app.uploads.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil || !stat.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	ext := path.Ext(name)
	for contentType, extension := range imageTypes {
		if ext == extension || (ext == ".jpeg" && extension == ".jpg") {
			w.Header().Set("Content-Type", contentType)
			break
		}
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeContent(w, r, name, stat.ModTime(), file)
}

func validUploadPath(value string) bool {
	name, ok := strings.CutPrefix(value, "/uploads/")
	return ok && uploadName.MatchString(name)
}
