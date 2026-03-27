package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("backend/.env")
	apiKey := os.Getenv("GCP_API_KEY")

	http.HandleFunc("/translate", func(w http.ResponseWriter, r *http.Request) {
		text := r.URL.Query().Get("text")
		if text == "" {
			http.Error(w, "Missing text parameter", http.StatusBadRequest)
			return
		}

		// Call GCP Translation API
		gcpURL := "https://translation.googleapis.com/language/translate/v2"
		payload := fmt.Sprintf(`{"q":"%s","target":"es"}`, text)

		req, err := http.NewRequest("POST", gcpURL, ioutil.NopCloser([]byte(payload)))
		if err != nil {
			http.Error(w, "Failed to create request", http.StatusInternalServerError)
			return
		}

		req.Header.Set("Content-Type", "application/json")
		req.URL.RawQuery = "key=" + apiKey

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil || resp.StatusCode != 200 {
			http.Error(w, "Failed to call GCP", http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		body, _ := ioutil.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})

	log.Println("Listening on http://localhost:8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
