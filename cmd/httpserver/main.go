package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"boot.williamsavvas.tv/internal/headers"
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

			if req.RequestLine.RequestTarget == "/yourproblem" {
				body = respond400()
				status = response.StatusBadRequest
			} else if req.RequestLine.RequestTarget == "/myproblem" {
				body = respond500()
				status = response.StatusInternalServerError
			} else if req.RequestLine.RequestTarget == "/video" {
				f, err := os.ReadFile("assets/vim.mp4")
				if err != nil {
					fmt.Println("Error reading video file:", err)
					body = respond500()
					status = response.StatusInternalServerError 
				} else {
					body = f
					h.Replace("Content-Length", fmt.Sprintf("%d", len(body)))
					h.Replace("Content-Type", "video/mp4")
				}
			} else if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/") {
				target := req.RequestLine.RequestTarget[len("/httpbin/"):]
				res, err := http.Get("https://httpbin.org/" + target)			
				if err != nil {
					fmt.Println("Error making request to httpbin:", err)
					body = respond500()
					status = response.StatusInternalServerError
				} else {
					w.WriteStatusLine(response.StatusOK)

					h.Delete("Content-Length")
					h.Replace("Transfer-Encoding", "chunked")
					h.Replace("Content-Type", "text/plain")
					h.Set("Trailer", "X-Content-Length")
					h.Set("Trailer", "X-Content-SHA256")
					w.WriteHeaders(h)
					
					fullBody := []byte{}
					for {
						data := make([]byte, 32)
						n, err :=res.Body.Read(data)
						if err != nil {
							break							
						}

						fullBody = append(fullBody, data[:n]...)
						w.WriteBody(fmt.Appendf(nil, "%x\r\n", n))
						w.WriteBody(data[:n])
						w.WriteBody([]byte("\r\n"))
					}
					w.WriteBody([]byte("0\r\n"))
					trailers := headers.NewHeaders()
					trailers.Set("X-Content-Length", fmt.Sprintf("%d", len(fullBody)))
					trailers.Set("X-Content-SHA256", fmt.Sprintf("%x", sha256.Sum256(fullBody)))
					w.WriteHeaders(trailers)

					return
				}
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
