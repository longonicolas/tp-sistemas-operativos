package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/apis"
	"github.com/sisoputnfrba/tp-golang/kernel/apisSend"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
)

func main() {
	var wg sync.WaitGroup

	// Inicializa el log y el config
	globals.Config = commons.InstanciarPaths[globals.ModuleConfig]()

	// Interfaz //

	mux := http.NewServeMux()
	mux.HandleFunc("POST /mensaje", commons.RecibirMensaje)
	mux.HandleFunc("/handshake", commons.HandshakeHandler)

	// Externas
	mux.HandleFunc("POST /DevolverHilo", apis.RecibirHiloDevuelto)

	// Syscalls
	mux.HandleFunc("POST /PROCESS_CREATE", apis.HandleProcessCreate)
	mux.HandleFunc("POST /PROCESS_EXIT", apis.HandlerProcessExit)
	mux.HandleFunc("POST /THREAD_CREATE", apis.HandlerThreadCreate)
	mux.HandleFunc("POST /THREAD_JOIN", apis.HandlerThreadJoin)
	mux.HandleFunc("POST /THREAD_CANCEL", apis.HandlerThreadCancel)
	mux.HandleFunc("POST /THREAD_EXIT", apis.HandlerThreadExit)
	mux.HandleFunc("POST /MUTEX_CREATE", apis.HandlerMutexCreate)
	mux.HandleFunc("POST /MUTEX_LOCK", apis.HandlerMutexLock)
	mux.HandleFunc("POST /MUTEX_UNLOCK", apis.HandlerMutexUnlock)
	mux.HandleFunc("POST /DUMP_MEMORY", apis.HandlerDumpMemory)
	mux.HandleFunc("POST /IO", apis.HandlerIO)

	// Testing
	mux.HandleFunc("GET /mostrarColas", apisSend.MostrarColas)

	// Inicio //

	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)

	log.Printf("El módulo kernel está a la escucha en el puerto %s", port)

	commons.EnviarMensaje("127.0.0.1", 8001, "msj desde kernel")
	commons.EnviarMensaje("127.0.0.1", 8004, "msj desde kernel")

	//go PlanificadorLargo()
	wg.Wait()
}
