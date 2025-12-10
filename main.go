package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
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

	go func() {
		time.Sleep(50 * time.Millisecond)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		srv.Shutdown(ctx)
	}()
}

var srv *http.Server

type ProgressReader struct {
	io.Reader
	total     int64
	read      int64
	unitShown int64
}

func (p *ProgressReader) Read(buf []byte) (int, error) {
	n, err := p.Reader.Read(buf)

	p.read += int64(n)
	currentUnits := p.read / (1024 * 1024 * 20)
	delta := currentUnits - p.unitShown

	if delta > 0 {
		fmt.Print(strings.Repeat("X", int(delta)))
		p.unitShown = currentUnits
	}

	return n, err
}

func recv() {
	srv = &http.Server{
		Addr:    ":8080",
		Handler: http.HandlerFunc(receiveHandler),
	}

	fmt.Println("ready to receive on :8080")
	err := srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		fmt.Println("server error:", err)
	}
}

func send() {
	client := &http.Client{}
	serverURL := "http://localhost:8080/receive"

	f, err := os.Open(os.Args[2])
	if err != nil {
		fmt.Println("failed to open file:", err)
		return
	}
	defer f.Close()

	// get filename and size
	info, _ := f.Stat()
	name := filepath.Base(os.Args[2])
	n := fmt.Sprintf("%d", info.Size())

	pr := &ProgressReader{Reader: f, total: info.Size()}

	req, err := http.NewRequest(http.MethodPost, serverURL, pr)

	if err != nil {
		fmt.Println("failed to create request:", err)
		return
	}

	// set metadata
	req.Header.Set("X-Filename", name)
	req.Header.Set("X-Size", n)
	req.ContentLength = info.Size()

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("failed to send request")
		return
	}
	defer resp.Body.Close()
	fmt.Println()

	respBody, err := io.ReadAll(resp.Body)

	fmt.Printf("%s\n", respBody)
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
