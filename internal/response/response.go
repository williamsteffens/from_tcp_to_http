package response

import (
	"fmt"
	"io"

	"boot.williamsavvas.tv/internal/headers"
)

type Response struct {
}

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusNotFound            StatusCode = 404
	StatusInternalServerError StatusCode = 500
)

func GetDefaultHeaders(contentLength int) *headers.Headers {
	h := headers.NewHeaders()
	h.Replace("Content-Type", "text/plain")
	h.Replace("Content-Length", fmt.Sprintf("%d", contentLength))
	h.Replace("Connection", "close")

	return h
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	switch statusCode {
	case StatusOK:
		_, err := w.Write([]byte("HTTP/1.1 200 OK\r\n"))
		if err != nil {
			return fmt.Errorf("failed to write status line: %w", err)
		}
	case StatusBadRequest:
		_, err := w.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		if err != nil {
			return fmt.Errorf("failed to write status line: %w", err)
		}
	case StatusNotFound:
		_, err := w.Write([]byte("HTTP/1.1 404 Not Found\r\n"))
		if err != nil {
			return fmt.Errorf("failed to write status line: %w", err)
		}
	case StatusInternalServerError:
		_, err := w.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
		if err != nil {
			return fmt.Errorf("failed to write status line: %w", err)
		}
	default:
		return fmt.Errorf("unsupported status code: %d", statusCode)
	}

	return nil
}

func WriteHeaders(w io.Writer, h *headers.Headers) error {
	b := []byte{}
	h.ForEach(func(k, v string) {
		b = fmt.Appendf(b, "%s,%s\r\n", k, v)
	})
	b = fmt.Appendf(b, "\r\n")

	_, err := w.Write(b)
	if err != nil {
		return fmt.Errorf("failed to write header separator: %w", err)
	}
	return nil
}

type Writer struct {
	writer io.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{
		writer: w,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	statusLine := []byte{}
	switch statusCode {
	case StatusOK:
		statusLine = []byte("HTTP/1.1 200 OK\r\n")
	case StatusBadRequest:
		statusLine = []byte("HTTP/1.1 400 Bad Request\r\n")
	case StatusNotFound:
		statusLine = []byte("HTTP/1.1 404 Not Found\r\n")
	case StatusInternalServerError:
		statusLine = []byte("HTTP/1.1 500 Internal Server Error\r\n")
	default:
		return fmt.Errorf("unsupported status code: %d", statusCode)
	}

	_, err := w.writer.Write(statusLine)
	return err
}

func (w *Writer) WriteHeaders(h *headers.Headers) error {
	b := []byte{}
	h.ForEach(func(k, v string) {
		b = fmt.Appendf(b, "%s,%s\r\n", k, v)
	})
	b = fmt.Appendf(b, "\r\n")

	_, err := w.writer.Write(b)
	if err != nil {
		return fmt.Errorf("failed to write header separator: %w", err)
	}
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.writer.Write(p)
	return n, err
}


// trailers... are... headers... and headers... are... field... lines...
// func (w *Writer) WriteTrailers(h headers.Headers) error 

// func (w *Writer) WriteChunkedBody(p []byte) (int, error)

// func (w *Writer) WriteChunkedBodyDone() (int, error)