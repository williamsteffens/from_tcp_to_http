package main

// import (
// 	"bytes"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net"
// )

// func getLinesChannel(f io.ReadCloser) <-chan string {
//     out := make(chan string)

//     go func() {
//         defer close(out)
//         defer f.Close()

//         str := ""
//         for {
//             data := make([]byte, 8)
//             n, err := f.Read(data)

//             data = data[:n]

//             if i := bytes.IndexByte(data, '\n'); i != -1 {
//                 str += string(data[:i])
//                 out <- str
//                 str = ""

//                 data = data[i + 1:]
//             }

//             str += string(data)

//             if err == io.EOF {
//                 break
//             }

//             if err != nil {
//                 log.Fatal(err)
//             }
//         }

//         if len(str) != 0 {
//             out <- str
//         }
//     }()

//     return out
// }

// func main() {
// 	addr := net.UDPAddr{
// 		Port: 42069,
// 		IP:   net.ParseIP("127.0.0.1"),
// 	}
// 	udpaddr, err := net.ResolveUDPAddr("udp", ":42069")
// 	listener, err := net.DialUDP("udp", nil, udpaddr)
// 	if err != nil {
// 		log.Fatal(err)
// 	}

//     for {
//         conn, err := listener.Accept()
//         if err != nil {
//             log.Fatal(err)
//         }   

//         for line := range getLinesChannel(conn) {
//             fmt.Printf("read %s\n", line)
//         }
//     }
// }
