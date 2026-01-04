package sfu

import (
	"errors"
	"sync"

	"github.com/pion/webrtc/v4"
)

type Room struct {
	AudioTrack *webrtc.TrackLocalStaticRTP
	VideoTrack *webrtc.TrackLocalStaticRTP
}

var (
	Rooms     = make(map[string]*Room)
	RoomsLock sync.RWMutex
)

func CreateRoom(roomID string) (*Room, error) {
	RoomsLock.Lock()
	defer RoomsLock.Unlock()

	if _, exists := Rooms[roomID]; exists {
		return nil, errors.New("room already exists")
	}

	audioTrack, err := webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus}, "audio", "pion")
	if err != nil {
		return nil, err
	}

	videoTrack, err := webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8}, "video", "pion")
	if err != nil {
		return nil, err
	}

	room := &Room{
		AudioTrack: audioTrack,
		VideoTrack: videoTrack,
	}
	Rooms[roomID] = room
	return room, nil
}

func GetRoom(roomID string) *Room {
	RoomsLock.RLock()
	defer RoomsLock.RUnlock()
	return Rooms[roomID]
}

func DeleteRoom(roomID string) {
	RoomsLock.Lock()
	defer RoomsLock.Unlock()
	delete(Rooms, roomID)
}

func SetupListener(pc *webrtc.PeerConnection, roomID string) error {
	room := GetRoom(roomID)
	if room == nil {
		return errors.New("room not found")
	}
	pc.AddTrack(room.AudioTrack)
	pc.AddTrack(room.VideoTrack)
	return nil
}

func SetupSpeaker(pc *webrtc.PeerConnection, roomID string) error {
	room := GetRoom(roomID)
	if room == nil {
		return errors.New("room not found")
	}

	pc.OnTrack(func(remoteTrack *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
		buf := make([]byte, 1500)
		for {
			n, _, err := remoteTrack.Read(buf)
			if err != nil {
				return
			}

			if remoteTrack.Kind() == webrtc.RTPCodecTypeAudio {
				room.AudioTrack.Write(buf[:n])
			} else {
				room.VideoTrack.Write(buf[:n])
			}
		}
	})
	return nil
}
