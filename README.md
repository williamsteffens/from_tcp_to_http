
TCP - packet ordering protocol
UDP - packet protocol

TCP over UDP

DTLS - TLS over UDP

## Network Test: 

### TCP (tea sea pee)

in one terminal:
go run . | tee /tmp/tcp.txt
(you can use cat to watch the output after in /tmp/tcp.txt or watch it live with tail -f /tmp/tcp.txt)

in another terminal use (netcat):
nc -v localhost 42069



### UDP
...

### HTTP

GET: curl http://localhost:42069/coffee
POST: curl -X POST -H "Content-Type: application/json" -d '{"flavor": "dark"}' http://localhost:42069/coffee (note: that you need to close the connection (nc) before the body shows. Why?)


curl -X POST http://localhost:42069/coffee \
-H 'Content-Type: application/json' \
-d '{"type": "dark mode", "size": "medium"}'



TDD mentioned??
do it for blackbox protocol stuff, or really anything that has a singular right answer (ITS WELLDEFINED)
makes less sense for stuff that does not fall into that category





HTTP Message

METHOD /resource-path PROTOCOL-VERSION\r\n (this is a request-line)(ends with "registered nurse" also known as CRLF)
field-name: (we call these headers)
field-name:
field-name:
field-name:
\r\n
[optional message-body]
[optional trailer] (could be something like a checksum of a file)

GET /cats HTTP/1.1\r\n
Host: meowtown.catnet\r\n
User-Agent: MysticOwl\r\n
Accept: application/json\r\n
Content-Length: 122\r\n
\r\n
{
    body
}