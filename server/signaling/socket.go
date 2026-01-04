package signaling

import (
	"encoding/json"
	"log"
	"mini-conference/server/sfu"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v4"
)

type Message struct {
	Type string `json:"type"`
	Data string `json:"data"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Print("Upgrade error:", err)
		return
	}
	defer conn.Close()

	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		log.Print("PeerConnection error:", err)
		return
	}
	defer pc.Close()

	// Setiap kali Pion nemu jalur (IP/Port) di sisi server, kirim ke browser
	pc.OnICECandidate(func(i *webrtc.ICECandidate) {
		if i == nil {
			return
		}
		candidateJSON, _ := json.Marshal(i.ToJSON())
		conn.WriteJSON(Message{
			Type: "candidate",
			Data: string(candidateJSON),
		})
	})

	for {
		var msg Message
		// Baca pesan JSON dari browser
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Println("User disconnected")
			break
		}

		// Pilah pesan berdasarkan Type
		switch msg.Type {
		case "role":
			if msg.Data == "speaker" {
				sfu.SetupSpeaker(pc) // Logic: Terima stream
			} else {
				sfu.SetupListener(pc) // Logic: Kasih stream
			}

		case "offer":
			handleOffer(conn, pc, msg.Data)

		case "candidate":
			HandleCandidate(pc, msg.Data)
		}
	}
}

func HandleCandidate(pc *webrtc.PeerConnection, data string) {
	candidate := webrtc.ICECandidateInit{}
	if err := json.Unmarshal([]byte(data), &candidate); err != nil {
		return
	}
	pc.AddICECandidate(candidate)
}

func handleOffer(conn *websocket.Conn, pc *webrtc.PeerConnection, data string) {
	offer := webrtc.SessionDescription{}
	json.Unmarshal([]byte(data), &offer)

	// 1. Simpan tawaran dari browser
	pc.SetRemoteDescription(offer)

	// 2. Server bikin jawaban (Answer)
	answer, _ := pc.CreateAnswer(nil)

	// 3. Simpan jawaban di server sendiri
	pc.SetLocalDescription(answer)

	// 4. Kirim jawaban balik ke browser via WebSocket
	answerJSON, _ := json.Marshal(answer)
	conn.WriteJSON(Message{Type: "answer", Data: string(answerJSON)})
}
