FROM golang:alpine AS build-stage

WORKDIR /app
COPY go.mod .
RUN go mod download
COPY . .

RUN go build -o bin/dcash ./cmd/dcash


FROM scratch
COPY --from=build-stage /app/bin/dcash dcash
CMD ["./dcash"] 
