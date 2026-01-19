package server

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"url_shortner/store"
)

type ShortenRequest struct {
	Url string `json:"url"`
}

type ShortenResponse struct {
	ShortUrl string `json:"short_url"`
	Status   string `json:"status"`
}

func ShortnerHandler(resp http.ResponseWriter, req *http.Request) {
	fmt.Println("Received request creating short URL")
	if req.Method != http.MethodPost {
		http.Error(resp, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var shortenReq ShortenRequest
	err := json.NewDecoder(req.Body).Decode(&shortenReq)
	if err != nil {
		http.Error(resp, "Bad request", http.StatusBadRequest)
		return
	}
	hash := sha256.Sum256([]byte(shortenReq.Url))
	shortUrl := base64.RawURLEncoding.EncodeToString(hash[:])
	store.GetDBDataStore().Set(shortUrl, shortenReq.Url)
	response := ShortenResponse{
		ShortUrl: shortUrl,
		Status:   "success",
	}
	resp.Header().Set("Content-Type", "application/json")
	json.NewEncoder(resp).Encode(response)
}
