package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	fmt.Println("uploading thumbnail for video", videoID, "by user", userID)

	// TODO: implement the upload here
	const maxMemory = 10 << 20
	r.ParseMultipartForm(maxMemory)

	// "thumbnail" should match the HTML form input name
	file, header, err := r.FormFile("thumbnail")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to parse form file", err)
		return
	}
	defer file.Close()

	mediaType := header.Header.Get("Content-Type")

	parsedType, _, err := mime.ParseMediaType(mediaType)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to retrieve media type", err)
		return
	}

	// For "image/png", strings.SplitAfterN gives ["image/", "png"]
	parts := strings.Split(parsedType, "/")
	if len(parts) != 2 || parts[1] == "" {
		respondWithError(w, http.StatusBadRequest, "unsupported media type", errors.New(parsedType))
		return
	}
	ext := parts[1] // "png"

	if ext != "png" && ext != "jpeg" {
		respondWithError(w, http.StatusBadRequest, "unsupported media type", errors.New(ext))
		return
	}

	videoMetadata, err := cfg.db.GetVideo(videoID)

	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unable read file from the form file", err)
		return
	}

	raw := make([]byte, 32)

	rand.Read(raw)

	encoded := base64.RawURLEncoding.EncodeToString(raw)

	filePath := filepath.Join(cfg.assetsRoot, encoded+"."+ext)

	f, err := os.Create(filePath)

	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to create file", err)
		return
	}

	if _, err := io.Copy(f, file); err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to copy file", err)
		return
	}

	dataUrl := fmt.Sprintf("http://localhost:%s/assets/%s.%s", cfg.port, encoded, ext)

	videoMetadata.ThumbnailURL = &dataUrl

	if err := cfg.db.UpdateVideo(videoMetadata); err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to update video", err)
		return
	}

	respondWithJSON(w, http.StatusOK, videoMetadata)
}
