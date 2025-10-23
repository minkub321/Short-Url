package main

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
)


var (
	urlStore = make(map[string]string)
	mu       sync.RWMutex
)


const (
	shortCodeLength = 6
	alphabet        = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)


func init() {
	rand.Seed(time.Now().UnixNano())
}


func generateShortCode() string {
	var sb strings.Builder
	k := len(alphabet)
	for i := 0; i < shortCodeLength; i++ {
		sb.WriteByte(alphabet[rand.Intn(k)])
	}
	return sb.String() 
}




func rootHandler(w http.ResponseWriter, r *http.Request) {

	
	if r.URL.Path != "/" && r.URL.Path != "/shorten" {
		shortCode := strings.TrimPrefix(r.URL.Path, "/")

		
		mu.RLock()
		longURL, ok := urlStore[shortCode]
		mu.RUnlock()

		if !ok {
			
			http.NotFound(w, r)
			return
		}

		
		http.Redirect(w, r, longURL, http.StatusFound)
		return
	}

	
	if r.URL.Path == "/" {
		if r.Method == "GET" {
		
			w.Header().Set("Content-Type", "text/html")
			
			io.WriteString(w, `
				<html>
					<head><title>Go URL Shortener</title></head>
					<body style="font-family: sans-serif; text-align: center; padding-top: 50px;">
						<h2>Go URL Shortener (Mini Project)</h2>
						<form action="/shorten" method="POST">
							<input type="text" name="url" placeholder="Paste your long URL here" size="50" required>
							<input type="submit" value="Shorten!">
						</form>
					</body>
				</html>
			`)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}


	if r.URL.Path == "/shorten" {
		if r.Method == "POST" {
			
			longURL := r.FormValue("url")
			if longURL == "" {
				http.Error(w, "URL is required", http.StatusBadRequest)
				return
			}

			
			shortCode := generateShortCode()
			

			
			mu.Lock()
			urlStore[shortCode] = longURL
			mu.Unlock()

			
			shortURL := fmt.Sprintf("http://localhost:8080/%s", shortCode)
			w.Header().Set("Content-Type", "text/html")
			
			io.WriteString(w, fmt.Sprintf(
				`<html><body style="font-family: sans-serif; text-align: center; padding-top: 50px;">
					<h2>Success!</h2>
					<p>Your short link is: <a href="%s" target="_blank">%s</a></p>
					<p><a href="/">Back to home</a></p>
				</body></html>`,
				shortURL, shortURL,
			))

		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
}


func main() {
	port := ":8080"
	fmt.Printf("Starting Go URL Shortener on http://localhost%s\n", port)


	http.HandleFunc("/", rootHandler)

	
	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}