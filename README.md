# tcp-communication-go
A communication tool , Minimal Go TCP server and client using goroutine-per-connection concurrency, mutex-protected room state, and session message replay

## Usage
1. Start the server:
   go run server.go
2. connect to the server on the compiled client:
   ./client ip:port
