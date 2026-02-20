# Go Chat Server

A chat server implementation in Go, featuring a server and client architecture.

## Project Structure

- `server/`: Contains the chat server implementation.
- `client/`: Contains the chat client implementation.

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes.

### Prerequisites

You need to have Go installed on your machine.
- [Go](https://go.dev/) (version 1.16 or later recommended)

### Running the Server

Navigate to the server directory and run the application:

```bash
cd server
go run .
```

Alternatively, you can build it first:
```bash
go build -o chat-server
./chat-server
```

### Running the Client

Open a new terminal, navigate to the client directory and run the application:

```bash
cd client
go run .
```

Alternatively, you can build it first:
```bash
go build -o chat-client
./chat-client
```

