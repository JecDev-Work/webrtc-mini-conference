package sfu

import (
	"sync"

	"github.com/pion/webrtc/v4"
)

var (
	AudioTrack *webrtc.TrackLocalStaticRTP
	VideoTrack *webrtc.TrackLocalStaticRTP
	ListLock   sync.RWMutex
)

func SetupListener(pc *webrtc.PeerConnection) {
	pc.AddTrack(AudioTrack)
	pc.AddTrack(VideoTrack)
}

func InitTracks() {
	var err error
	// Audio pake Opus
	AudioTrack, err = webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus}, "audio", "pion")
	if err != nil {
		panic(err)
	}

	// Video pake VP8
	VideoTrack, err = webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8}, "video", "pion")
	if err != nil {
		panic(err)
	}
}

func SetupSpeaker(pc *webrtc.PeerConnection) {
	pc.OnTrack(func(remoteTrack *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
		// Ember buat nampung paket data (MTU size standar 1500)
		buf := make([]byte, 1500)
		for {
			n, _, err := remoteTrack.Read(buf)
			if err != nil {
				return
			}

			// Cek ini audio atau video, lalu siram ke ember global
			if remoteTrack.Kind() == webrtc.RTPCodecTypeAudio {
				AudioTrack.Write(buf[:n])
			} else {
				VideoTrack.Write(buf[:n])
			}
		}
	})
}
