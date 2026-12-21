package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	// 1. Configuramos los logs (el diario de lo que ocurre) en formato JSON.
	// Esto facilita que herramientas de monitorización puedan leerlos luego.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 2. Decidimos en qué "puerta" (puerto) va a escuchar el programa.
	// Si no le indicamos nada desde fuera, usará el puerto 8080.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 3. Definimos qué direcciones (rutas) va a entender nuestro servidor:
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)         // Cuando alguien entre a la raíz
	mux.HandleFunc("/health", healthHandler) // Para comprobar si sigue vivo

	// 4. Encendemos el servidor y lo dejamos esperando peticiones.
	slog.Info("iniciando servidor", "puerto", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("error al iniciar el servidor", "error", err)
		os.Exit(1)
	}
}

// Qué responde cuando alguien abre http://tu-servidor:8080/
func homeHandler(w http.ResponseWriter, r *http.Request) {
	slog.Info("peticion recibida", "ruta", r.URL.Path, "metodo", r.Method)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "Hola DevSecOps! App en Go desplegada correctamente.")
}

// Qué responde cuando alguien abre http://tu-servidor:8080/health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"status":"ok"}`)
}