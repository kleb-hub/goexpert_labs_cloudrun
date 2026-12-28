# Estágio de build
FROM golang:1.20-alpine AS build

WORKDIR /app

# Copia apenas o necessário para o build do pacote server
COPY go.mod ./
COPY server/ ./server/

RUN go build -o server ./server

# Estágio final (imagem enxuta)
FROM alpine:3.19

# Necessário para chamadas HTTPS às APIs externas (ViaCEP/Open-Meteo)
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=build /app/server .

EXPOSE 8080

CMD ["./server"]
