package main

import (
	"log"
	"sync"

	pb "github.com/JoSe1411/grpc-chat/generated"
)

// 1 & 2. Define service type and Add shared state
type chatService struct {
	pb.UnimplementedChatServiceServer
	mu      sync.Mutex
	clients map[int64]chan *pb.ChatMessage
	nextID  int64
}

func newChatService() *chatService{
	return &chatService{
		clients: make(map[int64]chan *pb.ChatMessage),
		nextID: 1,
	}
}

func (s *chatService) addClient() (int64, chan *pb.ChatMessage){
	s.mu.Lock()
	defer s.mu.Unlock()

	id:= s.nextID
	s.nextID++

	clientChan := make(chan *pb.ChatMessage,32)
	s.clients[id] = clientChan

	return id,clientChan
}

func (s* chatService) removeClient(id int64){
	s.mu.Lock()
	defer s.mu.Unlock()

	if ch,ok := s.clients[id]; ok{
		delete(s.clients,id)
		close(ch)
	}
}

func (s *chatService) broadcast(msg *pb.ChatMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, ch := range s.clients {
		// Choice: Non-blocking send. If a client's buffer is full, they miss the message.
		select {
		case ch <- msg:
		default:
			log.Printf("Client %d is too slow, dropping message", id)
		}
	}
}

func (s *chatService) StreamChat(stream pb.ChatService_StreamChatServer) error {
    // 1. SETUP: Give the user an ID and a Mailbox (Pipe)
    clientID, outboundCh := s.addClient()
    
    // 2. CLEANUP: Ensure they are removed when the function ends
    defer s.removeClient(clientID)

    // 3. THE SENDER (Background Worker): 
    // This goroutine watches the pipe and pushes messages to the user's screen.
    go func() {
        for msg := range outboundCh {
            if err := stream.Send(msg); err != nil {
                return // If the connection breaks, stop the worker
            }
        }
    }()

    // 4. THE RECEIVER (Main Loop):
    // This loop listens for messages coming FROM the user.
    for {
        req, err := stream.Recv()
        if err == io.EOF {
            return nil // User disconnected normally
        }
        if err != nil {
            return err // A real error happened
        }

        // 5. THE HUB: Set the time and tell everyone else!
        req.Timestamp = time.Now().Unix()
        s.broadcast(req)
    }
}

