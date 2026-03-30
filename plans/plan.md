# gRPC Bidirectional Streaming Chat Room - Project Plan

## Overview
A starter project demonstrating gRPC bidirectional streaming through a simple chat room where clients can send and receive messages in real-time.

---

## Step 1: Environment Setup

### 1.1 Check if Go is installed
```bash
go version
```
If not installed, install from: https://go.dev/doc/install

### 1.2 Check if protoc is installed
```bash
protoc --version
```
If not installed, install from: https://github.com/protocolbuffers/protobuf/releases

### 1.3 Install Go protobuf plugins
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 1.4 Verify installations
```bash
which protoc-gen-go
which protoc-gen-go-grpc
protoc-gen-go --version
protoc-gen-go-grpc --version
```

---

## Step 2: Project Initialization

### 2.1 Create project directory structure
```
gRPC/
├── plans/
│   └── plan.md
├── proto/
│   └── chat.proto
├── generated/
├── server/
│   └── main.go
├── client/
│   └── main.go
└── go.mod
```

### 2.2 Initialize Go module
```bash
go mod init github.com/username/grpc-chat
```

### 2.3 Install gRPC dependencies
```bash
go get google.golang.org/grpc
go get google.golang.org/protobuf
```

---

## Step 3: Define Protocol Buffer Service

### 3.1 Create `proto/chat.proto`
Define:
- `ChatMessage` message with fields: `user` (string), `content` (string), `timestamp` (int64)
- `ChatService` with `StreamChat` RPC method that uses bidirectional streaming

### 3.2 Generate Go code
```bash
protoc --go_out=generated --go_opt=paths=source_relative \
       --go-grpc_out=generated --go-grpc_opt=paths=source_relative \
       proto/chat.proto
```

---

## Step 4: Implement gRPC Server

### 4.1 Create `server/main.go`
- Import generated pb package and grpc package
- Implement `ChatServiceServer` interface with `StreamChat` method
- Create a gRPC server instance
- Register the service
- Start listening on a port (e.g., `localhost:50051`)

### 4.2 Implement bidirectional streaming logic
- Accept incoming stream from client
- Use goroutines to handle:
  - Receiving messages from client
  - Sending responses back to client
- For echo functionality: receive message, send acknowledgment back

### 4.3 Add basic logging
- Log when client connects
- Log messages received
- Log when client disconnects

---

## Step 5: Implement gRPC Client

### 5.1 Create `client/main.go`
- Import generated pb package and grpc package
- Create gRPC connection to server
- Get client instance
- Call `StreamChat` to get bidirectional streams

### 5.2 Implement client streaming logic
- Use goroutines for:
  - Reading from stdin and sending to server
  - Receiving from server and printing to stdout
- Handle graceful shutdown when user types "exit"

### 5.3 Connect function
- Dial server with address `localhost:50051`
- Handle connection errors

---

## Step 6: Testing the Application

### 6.1 Start the server
```bash
go run server/main.go
```
Server should start and listen on port 50051.

### 6.2 Run first client (terminal 1)
```bash
go run client/main.go
```
Client connects and is ready to send messages.

### 6.3 Run second client (terminal 2)
```bash
go run client/main.go
```
Second client connects simultaneously.

### 6.4 Test message exchange
- Type messages in client 1 - should receive echo
- Type messages in client 2 - should receive echo
- Both clients should see server responses

### 6.5 Test disconnect
- Press Ctrl+C or type "exit" to disconnect gracefully

---

## Step 7: Optional Enhancements (Post-Starter)

If time permits, consider adding:
1. **Multi-client broadcast**: Server broadcasts messages to all connected clients
2. **User authentication**: Pass username in initial message
3. **Message history**: Store messages temporarily in memory
4. **Error handling**: Proper error returns and reconnection logic

---

## Key Learning Outcomes

1. **Understanding .proto files**: Service definition, message types, streaming directives
2. **Code generation**: How protobuf compiles to language-specific code
3. **Server implementation**: Implementing gRPC service interfaces
4. **Client implementation**: Establishing connections and calling streaming RPCs
5. **Bidirectional streaming mechanics**: Concurrent read/write with goroutines
6. **gRPC lifecycle**: Connection establishment, streaming, and graceful shutdown

---

## Example Expected Output

### Server Output:
```
Server started on port 50051
Client connected from 127.0.0.1:xxxxx
Received message from user1: Hello
Received message from user2: Hi there!
Client disconnected: user1
```

### Client Output:
```
Connected to gRPC server at localhost:50051
Enter your username: user1
[user1]: Hello
Server echoed: Hello
[user2]: Hi there!
Server echoed: Hi there!
```
