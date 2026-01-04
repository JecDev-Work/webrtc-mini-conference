# WebRTC Mini Conference

A modern, multi-room video conferencing application built with Go (Pion WebRTC) and Vanilla JavaScript. Designed with a "Theater Mode" experience for guests and streamlined controls for hosts.

## Features

### 🎭 Theater Experience (Guest)
-   **Cinema Layout:** Large screen display for the host's broadcast.
-   **Audience Grid:** Guests are displayed as icons below the main screen (max 16 per row).
-   **Seamless Joining:** Simple room code entry with validation.
-   **Interactive UI:** Toast notifications and easy-to-use "Leave" button.

### 🎙️ Host Controls
-   **Audio-First:** Starts with microphone enabled and camera disabled (Screen Share available).
-   **Screen Sharing:** One-click screen sharing to broadcast content to all guests.
-   **Auto-Generated Codes:** Room codes are automatically generated (6-character alphanumeric).
-   **Quick Copy:** Click the room code in the header to copy it to the clipboard.
-   **Room Management:** "Leave" button instantly closes the room for everyone.

### 🔧 Technical Highlights
-   **SFU Architecture:** Efficient media relay using Pion WebRTC (Selective Forwarding Unit).
-   **Real-time Signaling:** WebSocket-based signaling for instant connection.
-   **Smart Error Handling:** Prevents joining non-existent rooms and handles disconnects gracefully.
-   **No External Frameworks:** Pure Vanilla JS frontend for maximum performance and simplicity.

## Tech Stack

-   **Backend:** Go (Golang) 1.25+
-   **WebRTC:** Pion WebRTC v4
-   **Signaling:** Gorilla WebSocket
-   **Frontend:** HTML5, CSS3, Vanilla JavaScript

## Project Structure

```
.
├── main.go                 # Entry point, HTTP server (UI & Assets), and routing
├── go.mod                  # Go module definition
├── assets/
│   └── guest.webp          # Icon for guest users in the audience grid
├── server/
│   ├── sfu/
│   │   └── track.go        # SFU logic: Room management, Track handling (Opus/VP8)
│   └── signaling/
│       └── socket.go       # WebSocket signaling: Room generation, Offer/Answer exchange
└── ui/
    ├── index.html          # Landing page (Role selection)
    ├── host.html           # Host interface (Broadcaster controls)
    └── guest.html          # Guest interface (Theater mode)
```

## How to Run

1.  **Prerequisites:**
    -   Go 1.25 or later installed.
    -   A modern web browser (Chrome, Firefox, Edge).

2.  **Start the Server:**
    Open a terminal in the project root and run:
    ```bash
    go run main.go
    ```

3.  **Access the Application:**
    -   Open your browser and navigate to `http://localhost:9000`.

4.  **Usage Guide:**
    -   **Host:**
        1.  Select "Host a Meeting".
        2.  The room code is generated automatically. Click the code in the top-right to copy it.
        3.  Share the code with guests.
        4.  Use the bottom controls to toggle Mic or Share Screen.
    -   **Guest:**
        1.  Select "Join a Meeting".
        2.  Enter the 6-character Room Code provided by the host.
        3.  Enjoy the broadcast in theater mode!

## Notes

-   **Codecs:** Uses VP8 for video and Opus for audio.
-   **Network:** Designed for local network (LAN) or localhost. For deployment over the internet, a TURN server is recommended.
