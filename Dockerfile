FROM golang:1.26.3-alpine
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /devops-app

EXPOSE 8080

CMD [ "/devops-app" ]
