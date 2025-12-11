package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var (
	srv *http.Server
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: flux [send <ip:port> <file> | recv]")
		return
	}

	switch os.Args[1] {
	case "recv":
		recv()
	case "send":
		if len(os.Args) < 4 {
			fmt.Println("Usage: flux send <ip:port> <filepath>")
			return
		}
		send(os.Args[2], os.Args[3])
	}
}

func recv() {
	printLocalIPs()
	srv = &http.Server{
		Addr:    ":8080",
		Handler: http.HandlerFunc(recvHandler),
	}

	// fmt.Println("Receiver listening on :8080/receive")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Println("Server failed:", err)
	}
}

func recvHandler(w http.ResponseWriter, r *http.Request) {
	filename := r.Header.Get("X-Filename")
	if filename == "" {
		http.Error(w, "Missing filename", http.StatusBadRequest)
		return
	}

	path, err := getReceivePath(filename)
	if err != nil {
		http.Error(w, "Path error", 500)
		return
	}

	f, err := os.Create(path)
	if err != nil {
		http.Error(w, "File create error", 500)
		return
	}
	defer f.Close()

	n, err := io.Copy(f, r.Body)
	if err != nil {
		fmt.Println("Transfer interrupted:", err)
	}

	fmt.Printf("Received %d bytes → saved to %s\n", n, path)
	w.Write([]byte("received"))

	go func() {
		time.Sleep(time.Second * 2)
		srv.Shutdown(context.Background())
	}()
}

func getReceivePath(filename string) (string, error) {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, "flux")
	os.MkdirAll(dir, 0755)
	return filepath.Join(dir, filename), nil
}

func printLocalIPs() {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return
	}

	fmt.Println("Receiver available at:")
	for _, address := range addrs {
		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				fmt.Printf("  http://%s:8080/receive\n", ipnet.IP.String())
			}
		}
	}
}

func send(addr string, path string) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Println("File error:", err)
		return
	}
	defer f.Close()

	info, _ := f.Stat()

	url := "http://" + addr + "/receive"
	fmt.Println("Sending to", url)

	req, _ := http.NewRequest("POST", url, f)
	req.Header.Set("X-Filename", filepath.Base(path))
	req.ContentLength = info.Size()
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Send failed:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("Server says:", string(body))
}
