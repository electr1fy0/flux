package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func receiveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Incorrect method used", http.StatusMethodNotAllowed)
		return
	}
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, "flux", r.Header.Get("X-Filename"))

	os.MkdirAll(filepath.Join(home, "flux"), 0755)

	dst, _ := os.Create(path)
	defer dst.Close()
	io.Copy(dst, r.Body)

	w.Write([]byte("file saved"))
}

func recv() {
	http.HandleFunc("/receive", receiveHandler)

	fmt.Println("ready to receive on :8080")
	http.ListenAndServe(":8080", nil)
}

func send() {
	client := &http.Client{}
	rawData, _ := os.ReadFile(os.Args[2])
	n := fmt.Sprintf("%d", len([]byte(rawData)))

	serverURL := "http://localhost:8080/receive"
	req, err := http.NewRequest(http.MethodPost, serverURL, bytes.NewBuffer(rawData))
	if err != nil {
		fmt.Println("failed to create request:", err)
		return
	}
	name := filepath.Base(os.Args[2])

	req.Header.Set("X-Filename", name)
	req.Header.Set("X-Size", n)

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("failed to send request")
	}
	respBody, err := io.ReadAll(resp.Body)

	fmt.Printf("%s", respBody)
}

func main() {
	cmd := os.Args[1]

	switch cmd {
	case "recv":
		recv()
	case "send":
		send()
	}

}
