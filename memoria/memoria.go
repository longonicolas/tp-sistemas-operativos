package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/memoria/utils"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
)

func main() {

	var wg sync.WaitGroup

	// Inicializa el log y el config
	globals.Config = commons.InstanciarPaths[globals.ModuleConfig]()

	// Interfaz //

	mux := http.NewServeMux()
	mux.HandleFunc("/mensaje", commons.RecibirMensaje)
	mux.HandleFunc("/handshake", commons.HandshakeHandler) // PARA MANEJAR EL HANDSHAKE

	//
	//DevolverContexto
	mux.HandleFunc("/devolverContexto", utils.DevolverContexto)

	//Instrucciones
	mux.HandleFunc("/pedido_instruccion", utils.DevolverInstruccionACPU) //cambiar a pedido_instruccion

	// Inicio //

	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)

	log.Printf("El módulo memoria está a la escucha en el puerto %s", port)

	commons.EnviarMensaje("127.0.0.1", 8001, "msj desde memoria")

	wg.Wait()

}
