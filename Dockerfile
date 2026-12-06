FROM golang:1.21
WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN go mod tidy && go build -o eki-chain .
EXPOSE 8080
CMD ["./eki-chain"]
