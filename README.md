# WebRTC Mini Conference

A simple, multi-room video conferencing application built with Go (Pion WebRTC) and Vanilla JavaScript.

## Features

-   **Multi-Room Support:** Create and join specific rooms by ID.
-   **Role-Based Access:**
    -   **Host:** Creates the room, broadcasts video/audio, controls the session (mic toggle, screen share, end meeting).
    -   **Guest:** Joins an existing room to watch the broadcast in a theater-style layout.
-   **SFU Architecture:** Uses a Selective Forwarding Unit (SFU) approach where the server relays media from the host to multiple guests.
-   **Automatic Room Management:**
    -   Guests cannot join non-existent rooms.
    -   When the Host leaves, the room is automatically closed and all guests are disconnected.

## Tech Stack

-   **Backend:** Go (Golang)
-   **WebRTC Library:** Pion WebRTC v4
-   **Signaling:** WebSocket (Gorilla WebSocket)
-   **Frontend:** HTML5, CSS3, Vanilla JavaScript

## Project Structure

```
.
├── main.go                 # Entry point, HTTP server, and routing
├── go.mod                  # Go module definition
├── server/
│   ├── sfu/
│   │   └── track.go        # SFU logic: Room management, Track handling (Opus/VP8)
│   └── signaling/
│       └── socket.go       # WebSocket signaling: Offer/Answer exchange, Room logic
└── ui/
    ├── index.html          # Landing page (Role selection)
    ├── host.html           # Host interface (Broadcaster)
    └── guest.html          # Guest interface (Viewer)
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

4.  **Usage:**
    -   **To Host:** Click "Host a Meeting", enter a Room ID (e.g., `room1`), and click "Start Conference".
    -   **To Join:** Open a new tab/window, click "Join a Meeting", enter the *same* Room ID, and click "Join".

## Notes

-   The application uses VP8 for video and Opus for audio.
-   It is designed for local network or localhost usage. For deployment over the internet, a TURN server would be required.
