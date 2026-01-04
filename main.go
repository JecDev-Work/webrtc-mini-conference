package main

import (
	"fmt"
	"net/http"

	"mini-conference/server/sfu"
	"mini-conference/server/signaling"
)

func main() {
	// 1. Inisialisasi ember media
	sfu.InitTracks()

	// 2. Routing
	// Serve UI dari folder public
	http.Handle("/", http.FileServer(http.Dir("./ui/")))

	// Jalur Signaling
	http.HandleFunc("/ws", signaling.HandleWebSocket)

	// 3. Start
	fmt.Println("🚀 SERVER LIVE: http://localhost:9000")
	http.ListenAndServe(":9000", nil)
}
