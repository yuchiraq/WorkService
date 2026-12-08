package api

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/gen2brain/webp"
	"github.com/gin-gonic/gin"
	"project/internal/security"
)

func galleryRevision(info os.FileInfo) string {
	return fmt.Sprintf("%x-%x", info.ModTime().UnixNano(), info.Size())
}

func decodeGalleryImage(data []byte) (image.Image, string, error) {
	if len(data) > galleryMaxFileSize {
		return nil, "", errors.New("файл превышает 24 МБ")
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png" && format != "webp") {
		return nil, "", errors.New("нужен корректный JPEG, PNG или WebP")
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > 12000 || config.Height > 12000 || int64(config.Width)*int64(config.Height) > 50_000_000 {
		return nil, "", errors.New("слишком большое разрешение изображения (максимум 50 Мп)")
	}
	var decoded image.Image
	if format == "webp" {
		decoded, err = webp.Decode(bytes.NewReader(data), webp.Options{AutoRotate: true})
	} else {
		decoded, err = imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
	}
	if err != nil {
		return nil, "", errors.New("не удалось прочитать изображение")
	}
	return decoded, format, nil
}

func encodeGalleryImage(source image.Image, format string, turns int, resize bool) ([]byte, error) {
	turns = ((turns % 4) + 4) % 4
	switch turns {
	case 1:
		source = imaging.Rotate270(source)
	case 2:
		source = imaging.Rotate180(source)
	case 3:
		source = imaging.Rotate90(source)
	}
	if resize && (source.Bounds().Dx() > galleryMaxDimension || source.Bounds().Dy() > galleryMaxDimension) {
		source = imaging.Fit(source, galleryMaxDimension, galleryMaxDimension, imaging.Lanczos)
	}
	var encoded bytes.Buffer
	var err error
	switch format {
	case "webp":
		err = webp.Encode(&encoded, source, webp.Options{Quality: 86, Method: 5})
	case "jpeg":
		err = jpeg.Encode(&encoded, source, &jpeg.Options{Quality: galleryJPEGQuality})
	case "png":
		encoder := png.Encoder{CompressionLevel: png.BestCompression}
		err = encoder.Encode(&encoded, source)
	default:
		err = errors.New("неподдерживаемый формат")
	}
	return encoded.Bytes(), err
}

// Work files live in a subdirectory: the external site enumerates all regular files.
func writeGalleryFile(directory, name string, data []byte, mode os.FileMode) error {
	work, err := os.MkdirTemp(directory, ".gallery-work-")
	if err != nil {
		return err
	}
	defer os.Remove(work)
	tempPath := filepath.Join(work, "image")
	defer os.Remove(tempPath)
	f, err := os.OpenFile(tempPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	finalPath, err := galleryFilePath(directory, name)
	if err != nil {
		return err
	}
	return os.Rename(tempPath, finalPath)
}

func saveOptimizedGalleryImage(source io.Reader, directory, originalName string) (string, error) {
	data, err := io.ReadAll(io.LimitReader(source, galleryMaxFileSize+1))
	if err != nil {
		return "", err
	}
	decoded, _, err := decodeGalleryImage(data)
	if err != nil {
		return "", err
	}
	encoded, err := encodeGalleryImage(decoded, "webp", 0, true)
	if err != nil {
		return "", err
	}
	_, name, err := uniqueGalleryPath(directory, sanitizeGalleryBaseName(originalName), ".webp")
	if err != nil {
		return "", err
	}
	return name, writeGalleryFile(directory, name, encoded, 0o644)
}

func editGalleryImage(directory, name, revision string, turns int, optimize bool) (string, error) {
	path, info, err := regularGalleryFile(directory, name)
	if err != nil {
		return "", errors.New("изображение недоступно")
	}
	if revision == "" || revision != galleryRevision(info) {
		return "", errors.New("снимок уже изменён. Обновите страницу")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		_ = f.Close()
		return "", errors.New("снимок уже изменён. Обновите страницу")
	}
	current, err := io.ReadAll(io.LimitReader(f, galleryMaxFileSize+1))
	_ = f.Close()
	if err != nil {
		return "", err
	}
	if len(current) > galleryMaxFileSize {
		return "", errors.New("файл превышает 24 МБ")
	}
	decoded, _, err := decodeGalleryImage(current)
	if err != nil {
		return "", err
	}
	_, format, err := image.DecodeConfig(bytes.NewReader(current))
	if err != nil {
		return "", err
	}
	newName := name
	if optimize && format != "webp" {
		format = "webp"
		_, newName, err = uniqueGalleryPath(directory, sanitizeGalleryBaseName(name), ".webp")
		if err != nil {
			return "", err
		}
	}
	encoded, err := encodeGalleryImage(decoded, format, turns, optimize)
	if err != nil {
		return "", err
	}
	_, latest, err := regularGalleryFile(directory, name)
	if err != nil || galleryRevision(latest) != revision {
		return "", errors.New("снимок уже изменён. Обновите страницу")
	}
	if err := writeGalleryFile(directory, newName, encoded, info.Mode().Perm()); err != nil {
		return "", err
	}
	if newName != name {
		if err := os.Remove(path); err != nil {
			_ = os.Remove(filepath.Join(directory, newName))
			return "", err
		}
	}
	return newName, nil
}

func EditGalleryImage(c *gin.Context) {
	directory, err := galleryDirectory()
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	turns, err := strconv.Atoi(c.PostForm("turns"))
	if err != nil || turns < -3 || turns > 3 {
		c.JSON(400, gin.H{"error": "Некорректный угол поворота"})
		return
	}
	name := strings.TrimSpace(c.PostForm("filename"))
	select {
	case photoProcessing <- struct{}{}:
		defer func() { <-photoProcessing }()
	case <-c.Request.Context().Done():
		return
	}
	newName, err := editGalleryImage(directory, name, c.PostForm("revision"), turns, c.PostForm("optimize") == "1")
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	security.LogEvent("gallery_image_edited", fmt.Sprintf("user=%s file=%s result=%s turns=%d", c.GetString("userName"), name, newName, turns))
	notifyGalleryAdmins(c.GetString("userName"), "изменено изображение", []string{newName})
	c.Redirect(http.StatusSeeOther, "/gallery?ok=edited")
}
