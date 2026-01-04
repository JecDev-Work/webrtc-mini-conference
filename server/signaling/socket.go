package signaling

import (
	"encoding/json"
	"log"
	"math/rand"
	"mini-conference/server/sfu"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v4"
)

type Message struct {
	Type string `json:"type"`
	Data string `json:"data"`
}

type Participant struct {
	Conn *websocket.Conn
	Role string
}

type Room struct {
	ID     string
	Host   *Participant
	Guests map[*websocket.Conn]*Participant
	Lock   sync.Mutex
}

var (
	Rooms     = make(map[string]*Room)
	RoomsLock sync.Mutex
)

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

	var currentRoom *Room
	var currentParticipant *Participant
	var pc *webrtc.PeerConnection

	defer func() {
		if currentRoom != nil && currentParticipant != nil {
			currentRoom.Lock.Lock()
			if currentParticipant.Role == "host" {
				log.Printf("Host left room %s. Closing room.", currentRoom.ID)
				for _, guest := range currentRoom.Guests {
					guest.Conn.WriteJSON(Message{Type: "room_closed", Data: "Host has left the conference"})
					guest.Conn.Close()
				}
				currentRoom.Lock.Unlock()

				RoomsLock.Lock()
				delete(Rooms, currentRoom.ID)
				sfu.DeleteRoom(currentRoom.ID)
				RoomsLock.Unlock()
			} else {
				delete(currentRoom.Guests, conn)
				currentRoom.Lock.Unlock()
				broadcastUserList(currentRoom)
			}
		}
		if pc != nil {
			pc.Close()
		}
	}()

	pc, err = webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		log.Print("PeerConnection error:", err)
		return
	}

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
		err := conn.ReadJSON(&msg)
		if err != nil {
			break
		}

		switch msg.Type {
		case "create_room":
			roomID := generateRoomID()
			RoomsLock.Lock()
			for {
				if _, exists := Rooms[roomID]; !exists {
					break
				}
				roomID = generateRoomID()
			}

			_, err := sfu.CreateRoom(roomID)
			if err != nil {
				RoomsLock.Unlock()
				conn.WriteJSON(Message{Type: "error", Data: "Failed to create SFU room"})
				continue
			}

			newRoom := &Room{
				ID:     roomID,
				Guests: make(map[*websocket.Conn]*Participant),
			}
			participant := &Participant{Conn: conn, Role: "host"}
			newRoom.Host = participant
			Rooms[roomID] = newRoom
			RoomsLock.Unlock()

			currentRoom = newRoom
			currentParticipant = participant

			sfu.SetupSpeaker(pc, roomID)

			conn.WriteJSON(Message{Type: "room_created", Data: roomID})

		case "join_room":
			roomID := msg.Data
			RoomsLock.Lock()
			room, exists := Rooms[roomID]
			RoomsLock.Unlock()

			if !exists {
				conn.WriteJSON(Message{Type: "error", Data: "Room unavailable"})
				continue
			}

			room.Lock.Lock()
			participant := &Participant{Conn: conn, Role: "guest"}
			room.Guests[conn] = participant
			room.Lock.Unlock()

			currentRoom = room
			currentParticipant = participant

			err := sfu.SetupListener(pc, roomID)
			if err != nil {
				conn.WriteJSON(Message{Type: "error", Data: "Failed to join SFU room"})
				continue
			}

			conn.WriteJSON(Message{Type: "joined_success", Data: roomID})
			broadcastUserList(room)

		case "offer":
			handleOffer(conn, pc, msg.Data)

		case "candidate":
			HandleCandidate(pc, msg.Data)
		}
	}
}

func broadcastUserList(room *Room) {
	room.Lock.Lock()
	defer room.Lock.Unlock()

	count := len(room.Guests)
	data, _ := json.Marshal(map[string]int{"guest_count": count})

	msg := Message{Type: "user_update", Data: string(data)}

	if room.Host != nil {
		room.Host.Conn.WriteJSON(msg)
	}
	for _, guest := range room.Guests {
		guest.Conn.WriteJSON(msg)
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
	pc.SetRemoteDescription(offer)
	answer, _ := pc.CreateAnswer(nil)
	pc.SetLocalDescription(answer)
	answerJSON, _ := json.Marshal(answer)
	conn.WriteJSON(Message{
		Type: "answer",
		Data: string(answerJSON),
	})
}

func generateRoomID() string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
