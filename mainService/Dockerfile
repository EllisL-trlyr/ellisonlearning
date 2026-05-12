# syntax=docker/dockerfile:1
FROM golang:1.25
WORKDIR /src
COPY go.mod .
RUN go get github.com/gin-gonic/gin
RUN go mod download
COPY main.go .
RUN go build -o /bin/hello ./main.go

FROM ubuntu:latest
COPY --from=0 /bin/hello /bin/hello
CMD ["/bin/hello"]