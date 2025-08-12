package utils

import (
	"bufio"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

type Pagina struct {
	Numero int
	Marco  int
}

// Map que asocia el tid con nombre de archivo
var InstruccionesHilo = make(map[int]string)

func Buscar_instruccion(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var instruccion globalvar.Pedir_instruccion_memoria

	err := decoder.Decode(&instruccion)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar instruccion"))
		return
	}

	instruccionPath, err := Buscar_en_path(instruccion)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al buscar instruccion"))
		return
	}

	resp := globalvar.Instruccion{
		Instruccion: instruccionPath,
	}

	respuesta, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Error codificando mensaje: %s", err.Error())
	}

	w.WriteHeader(http.StatusOK)
	w.Write(respuesta)

}

func Crear_proceso(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	var proceso globalvar.Path_proceso
	err := decoder.Decode(&proceso)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar pcb"))
		return
	}

	// Asignar el path de instrucciones al hilo
	InstruccionesHilo[proceso.Tid] = proceso.Path

	// Simular un retraso en la respuesta
	time.Sleep(time.Duration(globals.Config.ResponseDelay) * time.Millisecond)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

func Buscar_en_path(instruccion globalvar.Pedir_instruccion_memoria) (string, error) {

	basePath := globals.Config.InstructionPath

	instructions_path := basePath + "/" + InstruccionesHilo[instruccion.Tid]

	objetivo, err := LeerLineaDeArchivo(instructions_path, instruccion.Program_counter)

	if err != nil {
		log.Println("Error al obtener instruccion")
		return "", err
	}

	return objetivo, nil

}

func LeerLineaDeArchivo(filePath string, lineNumber uint32) (string, error) {
	file, err := os.Open(filePath)

	if err != nil {
		return "", err
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	var lineCount uint32
	lineCount = 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				return line, nil
			} else {
				return "", err
			}
		}
		lineCount++
		if lineCount == lineNumber {
			return line, nil
		}
	}

}

func DevolverContexto(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		PID int `json:"pid"`
		TID int `json:"tid"`
	}

	// Decodificar el cuerpo de la solicitud
	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		http.Error(w, "Solicitud invalida", http.StatusBadRequest)
		return
	}

	// SOLO PARA CHECKPOINT 2, despues de checkpoint 2 usar BUSCAR_EN_PATH
	contexto := buscarContexto(requestData.PID, requestData.TID)
	if contexto == nil {
		http.Error(w, "Contexto no encontrado", http.StatusNotFound)
		return
	}

	// Serializa el contexto a JSON y envíalo en la respuesta
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(contexto)
	if err != nil {
		http.Error(w, "Error serializando JSON", http.StatusInternalServerError)
		return
	}

	log.Printf("## PID: %d, TID: %d - Contexto de Ejecución devuelto", requestData.PID, requestData.TID)

}

func DevolverInstruccionACPU(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Tid int `json:"tid"`
		PC  int `json:"pc"`
	}

	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		http.Error(w, "Solicitud invalida", http.StatusBadRequest)
		return
	}

	// SOLO PARA TESTEAR, despues usamos BUSCAR_EN_PATH
	instruccion := "MOV AX, 1" // BuscarInstruccion(requestData.Tid, requestData.PC)
	if instruccion == "" {
		http.Error(w, "Instrucción no encontrada", http.StatusNotFound)
		return
	}

	// Serializa la instrucción a JSON y se envia en la respuesta
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(instruccion)
	if err != nil {
		http.Error(w, "Error serializando JSON", http.StatusInternalServerError)
		return
	}

	log.Printf("## PID: %d - Instrucción devuelta", requestData.Tid)

}

////////////////// Funciones solo para testear //////////////////////

var contextos = []globalvar.ContextoEjecucion{
	{
		Tid: 1,
		Pid: 100,
		Registros: globalvar.Registros{
			PC:     0,
			AX:     1,
			BX:     2,
			CX:     3,
			DX:     4,
			EX:     5,
			FX:     6,
			GX:     7,
			HX:     8,
			Base:   1000,
			Limite: 2000,
		},
	},
}

// Función para buscar el contexto de ejecución
func buscarContexto(pid int, tid int) *globalvar.ContextoEjecucion {
	for _, contexto := range contextos {
		if contexto.Pid == pid && contexto.Tid == tid {
			return &contexto
		}
	}
	return nil
}

var (
	instrucciones = map[int]map[int]string{
		100: {
			1: "IO 1",
			2: "SUM AX BX",
		},
	}
	instruccionesMutex sync.RWMutex
)

func DevolverInstruccionACPU2(w http.ResponseWriter, r *http.Request) {
	var pedido globalvar.Pedir_instruccion_memoria

	err := json.NewDecoder(r.Body).Decode(&pedido)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	instruccionesMutex.RLock()
	defer instruccionesMutex.RUnlock()

	if tidMap, ok := instrucciones[pedido.Pid]; ok {
		if instruccion, ok := tidMap[pedido.Tid]; ok {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"instruccion": instruccion})

			log.Printf("Instrucción devuelta para PID: %d, TID: %d", pedido.Pid, pedido.Tid)
			return
		}
	}

	log.Printf("Instrucción no encontrada para PID: %d, TID: %d", pedido.Pid, pedido.Tid)
	http.Error(w, "Instrucción no encontrada", http.StatusNotFound)
}
