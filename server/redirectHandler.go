package server

import (
	"fmt"
	"net/http"
	"url_shortner/store"
)

func RedirectHandler(resp http.ResponseWriter, req *http.Request) {
	fmt.Println("Redirect short URL to original URL")
	if req.Method != http.MethodGet {
		http.Error(resp, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := req.URL.Path[1:] // Remove leading '/'
	url, exists := store.GetDBDataStore().Get(path)
	if !exists {
		http.Error(resp, "Bad request", http.StatusBadRequest)
		return
	}
	fmt.Println("Redirect Url is:", url)

	http.Redirect(resp, req, url, http.StatusFound)

}
