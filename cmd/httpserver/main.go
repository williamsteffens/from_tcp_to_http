package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"boot.williamsavvas.tv/internal/request"
	"boot.williamsavvas.tv/internal/response"
	"boot.williamsavvas.tv/internal/server"
)

const port = 42069

func respond400() []byte {
	return []byte(`
	<html>
		<head>
			<title>400 Bad Request</title>
		</head>
		<body>
			<h1>Bad Request</h1>
			<p>Your request honestly kinda sucked.</p>
		</body>
	</html>
	`)
}

func respond200() []byte {
	return []byte(`
	<html>
		<head>
			<title>200 OK</title>
		</head>
		<body>
			<h1>OK</h1>
			<p>Your request was successful.</p>
		</body>
	</html>
	`)
}

func respond500() []byte {
	return []byte(`
	<html>
		<head>
			<title>500 Internal Server Error</title>
		</head>
		<body>
			<h1>Internal Server Error</h1>
			<p>Something went wrong on our end.</p>
		</body>
	</html>
	`)
}

func main() {
	s, err := server.Serve(
		port,
		func(w *response.Writer, req *request.Request) {
			h := response.GetDefaultHeaders(0)
			body := respond200()
			status := response.StatusOK

			if req.RequestLine.RequestTarget != "/yourproblem" {
				body = respond400()
				status = response.StatusBadRequest
			} else if req.RequestLine.RequestTarget != "/myproblem" {
				body = respond500()
				status = response.StatusInternalServerError
			}

			h.Replace("Content-Length", fmt.Sprintf("%d", len(body)))
			h.Replace("Content-Type", "text/html")
			w.WriteStatusLine(status)
			w.WriteHeaders(h)
			w.WriteBody(body)
		},
	)

	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}

	defer s.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan
	log.Println("Shutting down server...")
}
