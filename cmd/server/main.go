package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	_ "github.com/lib/pq"
	"github.com/pion/webrtc/v3"

	repo "github.com/stazoloto/sfu_project/internal/repository/postgres"
	"github.com/stazoloto/sfu_project/internal/service"
	"github.com/stazoloto/sfu_project/internal/sfu"
)

var up = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func main() {
	db, err := sql.Open("postgres", "postgres://sfu_user:sfu_pswrd@localhost:5432/sfu_db?sslmode=disable")
	if err != nil {
		log.Fatal("database initialize error")
	}

	if err = db.Ping(); err != nil {
		log.Printf("database ping error: %s", err)
	}

	repos := repo.New(db)
	roomService := service.NewRoomService(
		repos.Users,
		repos.Rooms,
		repos.Participants,
	)

	s := sfu.NewSFU()

	http.Handle("/", http.FileServer(http.Dir("./web")))

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()

		peerID := r.URL.Query().Get("client_id")
		roomID := "room1"

		var peer *sfu.Peer

		for {
			_, data, err := ws.ReadMessage()
			if err != nil {
				_ = roomService.OnDisconnect(peerID)
				return
			}

			var msg sfu.Message
			if err := json.Unmarshal(data, &msg); err != nil {
				continue
			}

			switch msg.Type {
			case "join":
				if err = roomService.JoinRoom(roomID, peerID); err != nil {
					log.Println("service join error:", err)
					return
				}

				p, err := s.Join(roomID, peerID, ws)
				if err != nil {
					log.Println("join err:", err)
					return
				}
				peer = p

			case "offer":
				if peer == nil {
					p, err := s.Join(roomID, peerID, ws)
					if err != nil {
						return
					}
					peer = p
				}

				var offer webrtc.SessionDescription
				_ = json.Unmarshal(msg.Payload, &offer)

				if err := peer.PC.SetRemoteDescription(offer); err != nil {
					log.Println("setRemote(offer) err:", err)
					continue
				}

				answer, err := peer.PC.CreateAnswer(nil)
				if err != nil {
					continue
				}
				if err := peer.PC.SetLocalDescription(answer); err != nil {
					continue
				}

				payload, _ := json.Marshal(answer)
				sfu.Send(peer, sfu.Message{
					Type:    "answer",
					Room:    roomID,
					From:    "sfu",
					To:      peerID,
					Payload: payload,
				})

			case "answer":
				if peer == nil {
					continue
				}
				var ans webrtc.SessionDescription
				_ = json.Unmarshal(msg.Payload, &ans)

				if err := peer.PC.SetRemoteDescription(ans); err != nil {
					log.Println("setRemote(answer) err:", err)
					continue
				}
				s.OnClientAnswer(roomID, peerID)

			case "candidate":
				if peer == nil {
					continue
				}
				var c webrtc.ICECandidateInit
				_ = json.Unmarshal(msg.Payload, &c)
				_ = peer.PC.AddICECandidate(c)
			}
		}
	})

	log.Println("listening :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
