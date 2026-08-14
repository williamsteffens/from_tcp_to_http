# From TCP to HTTP

My course repo from the primagens course: https://www.boot.dev/lessons/b0cebf37-7151-48db-ad8a-0f9399f94c58<br>
Prime dogfooding his own course here: (https://www.youtube.com/watch?v=FknTw9bJsXM)

The course focuses on implementing HTTP using raw TCP as the starting point. It references the RFC for guiding on how to parse different parts of the protocol and highlights their structure.

Moreover, some focus goes into differentiating between TCP --- packet ordering protocol --- and UDP --- packet protocol. There is even a good joke about UDP, but you wouldn't get it... 

It also includes bits of knowledge and perspectives here and there like the idea of TLS over UDP and DTLS.

## Tests: 

Throughout the course different tests were carried out. Some using go test, others more manually to explore some of the tools that one might use when working with networking, namely nc (netcat) and curl (curl).

For the unit tests, they can be found under `internal/` in their relevant folders/packages, e.g. `headers/headers_test.go` for the headers.

The approach taking to tests was also something I want to highlight: There was some Test Driven Development (TDD mentioned??) but prime specified that he prefers to do TDD for blackbox protocol stuff, or really anything that has a singular right answer (i.e. IT'S WELL DEFINED) and thinks it makes less sense for stuff that does not fall into that category.

## Network Test Commands

As mentioned above there was some manually done tests using networking tools, of which I have compiled some examples below: 

### TCP (tea sea pee)

in one terminal: <br>
``go run <main.go file location> | tee /tmp/tcp.txt``  
(you can use cat to watch the output after in /tmp/tcp.txt or watch it live with tail -f /tmp/tcp.txt)

in another terminal use (netcat): <br>
`nc -v localhost 42069`

### UDP
<!-- TODO -->
TODO

### HTTP

GET: <br>
``curl http://localhost:42069/coffee``

POST: <br> 
``curl -X POST -H "Content-Type: application/json" -d '{"flavor": "dark"}' http://localhost:42069/coffee``

``curl -X POST http://localhost:42069/coffee \
-H 'Content-Type: application/json' \
-d '{"type": "dark mode", "size": "medium"}'``

### Chunked Encoding using httpbin

``curl --http1.1 -v https://httpbin.org/stream/100``

``echo -e "GET /httpbin/stream/100 HTTP/1.1\r\nHost: localhost:42069\r\nConnection: close\r\n\r\n" | nc localhost 42069``

## HTTP Message structure

A nice strcutured view + example of HTTP messages:

````
METHOD /resource-path PROTOCOL-VERSION\r\n (this is a request-line)(ends with "registered nurse" also known as CRLF) 
field-name: (we call these headers, the RFC does not) 
field-name: 
field-name: 
field-name:
\r\n
[optional message-body]
[optional trailer] (could be something like a checksum of a file) (we call these trailers, but footers sounds kinda nice too)
````
Example:
````
GET /cats HTTP/1.1\r\n 
Host: meowtown.catnet\r\n 
User-Agent: MysticOwl\r\n 
Accept: application/json\r\n 
Content-Length: 122\r\n 
\r\n 
{
    body
}
````

## Useful Mental Model

The most important takeaway from this project:

TCP/UDP
→ transport

HTTP
→
application protocol

curl / browser / application
→
HTTP client

Each layer has a different responsibility. TCP doesn't understand HTTP. HTTP doesn't need to know how Ethernet works. Your application sits on top and gives the transported bytes meaning. That separation is the foundation of network programming.