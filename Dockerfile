# --- ETAPA 1: Compilación ---
# Usamos una imagen que trae Go instalado para fabricar el programa
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Copiamos primero go.mod y preparamos el entorno
COPY go.mod ./
RUN go mod download

# Copiamos el resto de archivos y compilamos el programa en un único archivo llamado "server"
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# --- ETAPA 2: --- Producción ---
# Empezamos desde cero con un Linux mínimo (Alpine) que NO tiene Go ni herramientas de programación
FROM alpine:3.20

# Por seguridad, creamos un usuario normal sin permisos de administrador (root)
RUN adduser -D -g '' appuser

WORKDIR /app
# Nos traemos ÚNICAMENTE el archivo ejecutable "server" desde la Etapa 1
COPY --from=builder /app/server .

# Le decimos a Docker que ejecute el programa como ese usuario normal
USER appuser

# Documentamos que la app usa el puerto 8080
EXPOSE 8080

# La orden que arranca el programa al encender el contenedor
CMD ["./server"]