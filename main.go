package main

import (
	"fmt"
	"net/http"

	"mini-conference/server/signaling"
)

func main() {
	var ListenPort = ":4000"

	http.Handle("/", http.FileServer(http.Dir("./ui/")))
	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("./assets/"))))
	http.HandleFunc("/ws", signaling.HandleWebSocket)

	fmt.Printf("🚀 SERVER LIVE: http://localhost%s", ListenPort)

	http.ListenAndServe(ListenPort, nil)
}
