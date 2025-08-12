package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
)

func main() {
	var wg sync.WaitGroup

	// Inicializa el log y el config
	globals.Config = commons.InstanciarPaths[globals.ModuleConfig]()

	// Interfaz //

	// Crea un mux HTTP que va a gestionar las solicitudes entrantes
	mux := http.NewServeMux()

	// Cuando el servidor recibe una solicitud POST en la ruta /mensaje,
	// va a ejecutar la función RecibirMensaje
	mux.HandleFunc("/mensaje", commons.RecibirMensaje)
	mux.HandleFunc("/handshake", commons.HandshakeHandler)        // PARA MANEJAR EL HANDSHAKE
	mux.HandleFunc("/recibirTIDPID", globals.RecibirHilo)         // Recibe TID y PID de KERNEL
	mux.HandleFunc("POST /Interrupcion", globals.UpdateInterrupt) // Recibe la interrupcion de kernel

	// Inicio //d

	// Obtiene el puerto desde la configuración cargada y lo
	// formatea como una cadena para usarlo en el servidor HTTP.

	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)
	log.Printf("El módulo CPU está a la escucha en el puerto %s", port)

	commons.EnviarMensaje("127.0.0.1", 8003, "msj desde cpu")

	// Esperar a que todas las goroutines completen
	wg.Wait()
}
