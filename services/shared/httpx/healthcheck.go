package httpx

import (
	"net/http"
	"os"
	"time"
)

// RunHealthcheck handles the -health command.
func RunHealthcheck() {
	if len(os.Args) != 2 || os.Args[1] != "-health" {
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	client := &http.Client{
		Timeout: 4 * time.Second,
	}

	resp, err := client.Get(
		"http://127.0.0.1:" + port + "/ready",
	)

	if err != nil {
		os.Exit(1)
	}

	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		os.Exit(1)
	}

	os.Exit(0)
}
