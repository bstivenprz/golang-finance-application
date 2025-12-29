FROM golang:1.25.5-alpine

# Instala herramientas necesarias
RUN apk add --no-cache git bash

# Instala CompileDaemon
RUN go install github.com/githubnemo/CompileDaemon@latest

# Directorio de trabajo
WORKDIR /app

# Copia dependencias primero (mejor cache)
COPY go.mod go.sum ./
RUN go mod download

# Expone el puerto de la app
EXPOSE 8080

# Ejecuta CompileDaemon con hot reload
CMD ["CompileDaemon", \
     "--build=go build -o app cmd/api/main.go", \
     "--command=./app", \
     "--color=true"]