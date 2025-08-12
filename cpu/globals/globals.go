package globals

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

type ModuleConfig struct {
	IpMemory   string `json:"ip_memory"`
	PortMemory int    `json:"port_memory"`
	IpKernel   string `json:"ip_kernel"`
	PortKernel int    `json:"port_kernel"`
	Port       int    `json:"port"`
	LogLevel   string `json:"log_level"`
}

var Config *ModuleConfig
var Registros *globalvar.Registros
var HayInterrupcion bool = false
var MotivoInterrupcion string = ""

func RecibirHilo(w http.ResponseWriter, r *http.Request) {

	var paquete globalvar.Paquete_TidPid

	// Decodifica el hilo enviado por el Kernel
	err := json.NewDecoder(r.Body).Decode(&paquete)
	if err != nil {
		http.Error(w, "Error al decodificar PID/TID", http.StatusBadRequest)
		return
	}

	// Mostrar los valores recibidos
	fmt.Printf("Recibido TID: %d, PID: %d\n", paquete.Tid, paquete.Pid)

	//confirmar la recepción
	responseMessage := fmt.Sprintf("TID %d y PID %d recibidos correctamente", paquete.Tid, paquete.Pid)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(responseMessage))

	// Llama a la función para solicitar el contexto de ejecución a la Memoria

	log.Printf("## PID: %d - Recibiendo Contexto de ejecucion", paquete.Tid)

	contexto := SolicitarContextoMemoria(paquete.Pid, paquete.Tid)
	if contexto == nil {
		http.Error(w, "Error al obtener el contexto de memoria", http.StatusInternalServerError)
		return
	}
	log.Printf("## PID: %d - Contexto de ejecucion recibido: %+v", paquete.Pid, contexto)

	//CicloDeInstruccion(contexto)

	PedirInstruccionMemoria(paquete.Pid, paquete.Tid, contexto.Registros.PC) //(PARA PROBAR)
	EjecutarProceso(contexto)                                                //(PARA PROBAR)
}

func SolicitarContextoMemoria(pid int, tid int) *globalvar.ContextoEjecucion {

	requestBody, err := json.Marshal(map[string]int{
		"pid": pid,
		"tid": tid,
	})
	if err != nil {
		log.Printf("Error creando el cuerpo de la solicitud")
		return nil
	}

	// Crea la solicitud para la Memoria
	url := fmt.Sprintf("http://%s:%d/devolverContexto", Config.IpMemory, Config.PortMemory)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Printf("Error enviando la solicitud de contexto")
		return nil
	}
	defer resp.Body.Close()

	log.Printf("## TID: %d - Solicito Contexto Ejecución", tid)

	var contexto globalvar.ContextoEjecucion
	err = json.NewDecoder(resp.Body).Decode(&contexto)
	if err != nil {
		log.Printf("Error decodificando mensaje de solicitud de contexto")
		return nil
	}

	return &contexto
}

func PedirInstruccionMemoria(pidProceso int, tidProceso int, pcProceso uint32) (string, error) {
	pedido := globalvar.Pedir_instruccion_memoria{
		Pid:             pidProceso,
		Tid:             tidProceso,
		Program_counter: pcProceso,
	}

	body, err := json.Marshal(pedido)
	if err != nil {
		log.Printf("Error codificando mensaje: %s", err.Error())
		return "", err
	}

	url := fmt.Sprintf("http://%s:%d/pedido_instruccion", Config.IpMemory, Config.PortMemory)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error enviando mensaje a ip:%s puerto:%d: %s", Config.IpMemory, Config.PortMemory, err.Error())
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Error en la respuesta del servidor: %s", resp.Status)
		return "", fmt.Errorf("error en la respuesta del servidor: %s", resp.Status)
	}

	var instruccionEjecutar globalvar.Instruccion
	err = json.NewDecoder(resp.Body).Decode(&instruccionEjecutar)
	if err != nil {
		log.Printf("Error decodificando respuesta: %s", err.Error())
		return "", err
	}

	log.Printf("Instrucción recibida: %s", instruccionEjecutar.Instruccion)
	return instruccionEjecutar.Instruccion, nil
}

func CicloDeInstruccion(contexto *globalvar.ContextoEjecucion) {

	for {
		// Fetch desde la memoria
		instruccion, err := Fetch(contexto)
		if err != nil {
			log.Println("Error en Fetch:", err)
		}

		// Decode
		log.Printf("Instrucción obtenida: %s", instruccion)

		// Execute
		err2 := EjecutarProceso(contexto)
		if err2 {
			log.Println("Error en la ejecución")
			break
		}

		CheckInterrupt(*contexto)
	}
}

func Fetch(unProceso *globalvar.ContextoEjecucion) (string, error) {

	pid_proceso := unProceso.Pid
	tid_proceso := unProceso.Tid
	pc_proceso := unProceso.Registros.PC

	log.Printf("## TID: %d - FETCH - Program counter: %d", tid_proceso, pc_proceso)

	fetch, err := PedirInstruccionMemoria(pid_proceso, tid_proceso, pc_proceso)
	if err != nil {
		log.Println("Error al pedir instruccion a memoria")
		return "", err
	}

	return fetch, nil

}

// EXECUTE
func EjecutarProceso(unProceso *globalvar.ContextoEjecucion) bool {

	instruccion, err := Fetch(unProceso)

	if err != nil {
		log.Println("Error al obtener instruccion")
		return false
	}

	//palabras es un slice con cada palabra de "instruccion" en una celda distinta
	//separadas por el espacio " "
	palabras := strings.Split(instruccion, " ")
	switch palabras[0] {

	case "SET":

		unProceso.Registros.PC++

		registro := palabras[1]

		valor := strings.TrimRight(palabras[2], "\n") //le saca el espacio a la celda

		log.Printf("TID: %d - Ejecutando: SET - %s %s", unProceso.Tid, registro, valor)

		valorInt, err := strconv.Atoi(valor) //convierte el tercer valor de "palabras" de string a int

		if err != nil {
			fmt.Println("Error al convertir el string a entero:", err)
			return false
		}

		valorInt32 := uint32(valorInt)

		SetearValorRegistro(registro, unProceso, valorInt32)

		log.Printf("Registros: %+v", unProceso.Registros) //BORRAR

		log.Printf("TID: %d - Ejecutado SET - %s = %d", unProceso.Tid, registro, valorInt32)

	case "SUM":

		unProceso.Registros.PC++

		registroDestino := palabras[1]
		registroOrigen := strings.TrimRight(palabras[2], "\n")

		log.Printf("TID: %d - Ejecutando: SUM - %s %s", unProceso.Tid, registroDestino, registroOrigen)

		valorDestino, err := ObtenerValorDeRegistro(registroDestino, unProceso)

		if err != nil {
			log.Println("Error al obtener valor de registro")
			return false
		}

		valorOrigen, err := ObtenerValorDeRegistro(registroOrigen, unProceso)

		if err != nil {
			log.Println("Error al obtener valor de registro")
			return false
		}

		suma := valorDestino + valorOrigen

		SetearValorRegistro(registroDestino, unProceso, suma)

		log.Printf("TID: %d - Ejecutado SUM - %s = %d", unProceso.Tid, registroDestino, suma)

	case "SUB":

		unProceso.Registros.PC++

		registroDestino := palabras[1]
		registroOrigen := strings.TrimRight(palabras[2], "\n")

		log.Printf("TID: %d - Ejecutando: SUB - %s %s", unProceso.Tid, registroDestino, registroOrigen)

		var valorDestino, valorOrigen uint32
		var err error

		valorDestino, err = ObtenerValorDeRegistro(registroDestino, unProceso)

		if err != nil {
			log.Println("Error al obtener valor de registro")
			return false
		}

		valorOrigen, err = ObtenerValorDeRegistro(registroOrigen, unProceso)

		if err != nil {
			log.Println("Error al obtener valor de registro")
			return false
		}

		resta := valorDestino - valorOrigen

		SetearValorRegistro(registroDestino, unProceso, resta)

		log.Printf("TID: %d - Ejecutado SUB - %s = %d", unProceso.Tid, registroDestino, resta)

	case "JNZ":

		registro := palabras[1]
		instruccion := strings.TrimRight(palabras[2], "\n")

		valorInt, err := strconv.Atoi(instruccion)

		if err != nil {
			fmt.Println("Error al convertir el string a entero:", err)
			return false
		}

		valorInt32 := uint32(valorInt)

		valorRegistro, err := ObtenerValorDeRegistro(registro, unProceso)

		log.Printf("TID: %d - Ejecutando: JNZ - %s %s", unProceso.Tid, registro, instruccion)

		if err != nil {
			log.Println("Error al obtener valor de registro")
			return false
		}

		if valorRegistro != 0 {
			unProceso.Registros.PC = valorInt32
			log.Printf("TID: %d - Ejecutado JNZ, se ha actualizado el PC a %d", unProceso.Tid, valorInt32)
		} else {
			log.Printf("TID: %d - Ejecutado JNZ, el valor del registro es 0, no se ha actualizado el PC", unProceso.Tid)
			unProceso.Registros.PC++
		}

	case "LOG":

		unProceso.Registros.PC++

		registro := palabras[1]

		log.Printf("TID: %d - Ejecutado LOG, el valor del registro es %s", unProceso.Tid, registro)

	case "READ_MEM":

		unProceso.Registros.PC++

		registroDatos := palabras[1]
		registroDireccion := strings.TrimRight(palabras[2], "\n")

		log.Printf("TID: %d - Ejecutando: READ_MEM - %s %s", unProceso.Tid, registroDatos, registroDireccion)

		// Obtener la dirección lógica del registroDireccion
		direccionLogica, err := ObtenerValorDeRegistro(registroDireccion, unProceso)
		if err != nil {
			log.Println("Error al obtener la dirección lógica del registro")
			return false
		}

		// convierte la dir logica en una dir fisica de la RAM
		direccionFisica := MMU(direccionLogica, unProceso.Registros.Base, unProceso.Registros.Limite)
		if direccionFisica == 0 {
			log.Println("Error al traducir dirección lógica a física")
			DevolverTID()
			commons.EnviarMensaje("127.0.0.1", 8003, "Segmentation fault")
			return false
		}

		// Busca con la dir fisica de la RAM el contenido que hay en memoria en esa
		// posicion fisica
		valorMemoria, err := LeerDeMemoria(direccionFisica)
		if err != nil {
			log.Println("Error al leer memoria")
			return false
		}

		// Almacenar el valor leído en el registro de destino
		err = SetearValorRegistro(registroDatos, unProceso, valorMemoria)
		if err != nil {
			log.Println("Error al setear el valor en el registro")
			return false
		}

		log.Printf("TID: %d - Ejecutado READ_MEM - %s = %d", unProceso.Tid, registroDatos, valorMemoria)

	case "WRITE_MEM":

		unProceso.Registros.PC++

		// Obtener los registros de datos y dirección
		registroDatos := palabras[1]
		registroDireccion := strings.TrimRight(palabras[2], "\n")

		log.Printf("TID: %d - Ejecutando: WRITE_MEM - %s %s", unProceso.Tid, registroDatos, registroDireccion)

		direccionLogica, err := ObtenerValorDeRegistro(registroDireccion, unProceso)

		if err != nil {
			log.Println("Error al obtener valor de registro de direccion")
			return false
		}

		// Traducir la dirección lógica a dirección física de la RAM
		// convierte la dir logica en una dir fisica de la RAM
		direccionFisica := MMU(direccionLogica, unProceso.Registros.Base, unProceso.Registros.Limite)
		if direccionFisica == 0 {
			log.Println("Error al traducir dirección lógica a física")
			DevolverTID()
			commons.EnviarMensaje("127.0.0.1", 8003, "Segmentation fault")
			return false
		}

		// Obtener el valor del registro de datos
		valorDatos, err := ObtenerValorDeRegistro(registroDatos, unProceso)

		if err != nil {
			log.Println("Error al obtener valor de registro de datos")
			return false
		}

		// Escribir el valor en la memoria en la dirección física
		err = EscribirMemoria(direccionFisica, valorDatos)

		if err != nil {
			log.Println("Error al escribir en memoria")
			return false
		}

		log.Printf("TID: %d - Ejecutado WRITE_MEM - Valor %d escrito en la dirección física %d", unProceso.Tid, valorDatos, direccionFisica)

	case "PROCESS_CREATE":
		unProceso.Registros.PC++
		archivo := palabras[1]
		tamanio, err := strconv.Atoi(palabras[2])
		if err != nil {
			log.Println("Error al convertir el tamaño a entero:", err)
			return false
		}
		prioridad, err := strconv.Atoi(palabras[3])
		if err != nil {
			log.Println("Error al convertir la prioridad a entero:", err)
			return false
		}

		paquete := globalvar.Request_PROCESS_CREATE{
			NombreArchivo:  archivo,
			Tamanio:        tamanio,
			PrioridadHilo0: prioridad,
		}
		EnviarKernel[globalvar.Request_PROCESS_CREATE](paquete, "PROCESS_CREATE")

		log.Printf("TID: %d - Ejecutado PROCESS_CREATE - El archivo es %s, el tamaño es %d y la prioridad es %d", unProceso.Tid, archivo, tamanio, prioridad)

	case "PROCESS_EXIT":
		unProceso.Registros.PC++

		paquete := globalvar.Request_PROCESS_EXIT{}
		EnviarKernel[globalvar.Request_PROCESS_EXIT](paquete, "PROCESS_EXIT")

		log.Printf("TID: %d - Ejecutado PROCESS_EXIT", unProceso.Tid)
	case "THREAD_CREATE":
		unProceso.Registros.PC++
		archivo := palabras[1]
		prioridad, err := strconv.Atoi(palabras[2])
		if err != nil {
			log.Println("Error al convertir la prioridad a entero:", err)
			return false
		}

		paquete := globalvar.Request_THREAD_CREATE{
			NombreArchivo: archivo,
			Prioridad:     prioridad,
		}
		EnviarKernel[globalvar.Request_THREAD_CREATE](paquete, "THREAD_CREATE")

		log.Printf("TID: %d - Ejecutado THREAD_CREATE - El archivo es %s y la prioridad es %d", unProceso.Tid, archivo, prioridad)

	case "THREAD_JOIN":
		unProceso.Registros.PC++
		tid, err := strconv.Atoi(palabras[1])
		if err != nil {
			log.Println("Error al convertir el TID a entero:", err)
			return false
		}

		paquete := globalvar.Request_THREAD_JOIN{
			Tid: tid,
		}
		EnviarKernel[globalvar.Request_THREAD_JOIN](paquete, "THREAD_JOIN")

		log.Printf("TID: %d - Ejecutado THREAD_JOIN - El TID es %d", unProceso.Tid, tid)

	case "THREAD_CANCEL":
		unProceso.Registros.PC++
		tid, err := strconv.Atoi(palabras[1])
		if err != nil {
			log.Println("Error al convertir el TID a entero:", err)
			return false
		}

		paquete := globalvar.Request_THREAD_CANCEL{
			Tid: tid,
		}
		EnviarKernel[globalvar.Request_THREAD_CANCEL](paquete, "THREAD_CANCEL")

		log.Printf("TID: %d - Ejecutado THREAD_CANCEL - El TID es %d", unProceso.Tid, tid)

	case "THREAD_EXIT":
		unProceso.Registros.PC++

		paquete := globalvar.Request_THREAD_EXIT{}
		EnviarKernel[globalvar.Request_THREAD_EXIT](paquete, "THREAD_EXIT")

		log.Printf("TID: %d - Ejecutado THREAD_EXIT", unProceso.Tid)

	case "MUTEX_CREATE":
		unProceso.Registros.PC++
		recurso := palabras[1]

		paquete := globalvar.Request_MUTEX_CREATE{
			Recurso: recurso,
		}
		EnviarKernel[globalvar.Request_MUTEX_CREATE](paquete, "MUTEX_CREATE")

		log.Printf("TID: %d - Ejecutado MUTEX_CREATE - El recurso es %s", unProceso.Tid, recurso)

	case "MUTEX_LOCK":
		unProceso.Registros.PC++
		recurso := palabras[1]

		paquete := globalvar.Request_MUTEX_LOCK{
			Recurso: recurso,
		}
		EnviarKernel[globalvar.Request_MUTEX_LOCK](paquete, "MUTEX_LOCK")

		log.Printf("TID: %d - Ejecutado MUTEX_LOCK - El recurso es %s", unProceso.Tid, recurso)

	case "MUTEX_UNLOCK":
		unProceso.Registros.PC++
		recurso := palabras[1]

		paquete := globalvar.Request_MUTEX_UNLOCK{
			Recurso: recurso,
		}
		EnviarKernel[globalvar.Request_MUTEX_UNLOCK](paquete, "MUTEX_UNLOCK")

		log.Printf("TID: %d - Ejecutado MUTEX_UNLOCK - El recurso es %s", unProceso.Tid, recurso)

	case "DUMP_MEMORY":
		unProceso.Registros.PC++

		paquete := globalvar.Request_DUMP_MEMORY{}
		EnviarKernel[globalvar.Request_DUMP_MEMORY](paquete, "DUMP_MEMORY")

		log.Printf("TID: %d - Ejecutado DUMP_MEMORY", unProceso.Tid)

	case "IO":
		unProceso.Registros.PC++
		tiempo, err := strconv.Atoi(palabras[1])
		if err != nil {
			log.Println("Error al convertir el tiempo a entero:", err)
			return false
		}
		log.Printf("TID: %d - Ejecutando: IO - El valor del tiempo es %s", unProceso.Tid, palabras[1])

		paquete := globalvar.Request_IO{
			Tiempo: tiempo,
		}
		EnviarKernel[globalvar.Request_IO](paquete, "IO")
	}
	log.Printf("## TID: %d - Actualizo contexto de ejecucion", unProceso.Tid)
	return true
}

func UpdateInterrupt(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_Motivo
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}

	HayInterrupcion = true
	MotivoInterrupcion = paquete.Motivo

	w.WriteHeader(http.StatusOK)
}
func CheckInterrupt(contexto globalvar.ContextoEjecucion) {
	if !HayInterrupcion {
		return
	}
	HayInterrupcion = false
	GuardarContexto(contexto)
	DevolverTID()
	/*
		log.Printf("PID: %d, TID: %d - Se ha detectado una interrupción", unProceso.Pid, unProceso.Tid)
		log.Printf("PID: %d, TID: %d - Contexto guardado y devuelto al Kernel", unProceso.Pid, unProceso.Tid)
	*/
}
func DevolverTID() {
	paquete := globalvar.Paquete_Motivo{
		Motivo: MotivoInterrupcion,
	}
	MotivoInterrupcion = ""
	EnviarKernel[globalvar.Paquete_Motivo](paquete, "DevolverHilo")
}
func GuardarContexto(contexto globalvar.ContextoEjecucion) {
	EnviarMemoria[globalvar.ContextoEjecucion](contexto, "interrupt")
}

func LoadConfig(path string) error {

	// Abre el configFile (path),
	// Si lo abre, configFile contendrá un puntero al archivo abierto y err = nil.
	configFile, err := os.Open(path)

	if err != nil {
		return err
	}

	// Garantizamos que se cierre el configFile, aunque ocurra un error después.
	defer configFile.Close()

	decoder := json.NewDecoder(configFile)
	Config = &ModuleConfig{}

	// Usa el decoder para leer el configFile
	err = decoder.Decode(Config)

	if err != nil {
		return err
	}

	return nil
}

func SetearValorRegistro(registro string, unProceso *globalvar.ContextoEjecucion, unValor uint32) error {

	//cambia el valor de un registro por el pasado por parametro

	switch registro {
	case "PC":
		unProceso.Registros.PC = unValor
	case "AX":
		unProceso.Registros.AX = unValor
	case "BX":
		unProceso.Registros.BX = unValor
	case "CX":
		unProceso.Registros.CX = unValor
	case "DX":
		unProceso.Registros.DX = unValor
	case "EX":
		unProceso.Registros.EX = unValor
	case "FX":
		unProceso.Registros.FX = unValor
	case "GX":
		unProceso.Registros.GX = unValor
	case "HX":
		unProceso.Registros.HX = unValor
	default:
		return fmt.Errorf("registro no válido: %s", registro)
	}

	return nil
}

func ObtenerValorDeRegistro(registro string, unProceso *globalvar.ContextoEjecucion) (uint32, error) {

	//establece en una variable de tipo UINT32 el valor de un registro y lo retorna

	var valor uint32

	switch registro {
	case "PC":
		valor = unProceso.Registros.PC
	case "AX":
		valor = unProceso.Registros.AX
	case "BX":
		valor = unProceso.Registros.BX
	case "CX":
		valor = unProceso.Registros.CX
	case "DX":
		valor = unProceso.Registros.DX
	case "EX":
		valor = unProceso.Registros.EX
	case "FX":
		valor = unProceso.Registros.FX
	case "GX":
		valor = unProceso.Registros.GX
	case "HX":
		valor = unProceso.Registros.HX
	}

	return valor, fmt.Errorf("registro no válido: %s", registro)
}

//Manejo de syscalls

func EnviarKernel[tipoPaquete any](paquete tipoPaquete, destino string) bool {

	ip := Config.IpKernel
	port := Config.PortKernel
	for {
		if commons.Handshake(ip, port) {
			body, err := json.Marshal(paquete)
			if err != nil {
				log.Printf("Error al formatear el paquete: %s", err.Error())
			}

			url := fmt.Sprintf("http://%s:%d/%s", ip, port, destino)
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
			if err != nil {
				log.Printf("Error enviando paquete a ip:%s puerto:%d", ip, port)
			}
			log.Printf("Respuesta sobre el paquete enviado: %s", resp.Status)

			if resp.Status == "200 OK" {
				return true
			} else {
				return false
			}
		}
		log.Println("Handshake cpu-kernel fallido")
		time.Sleep(time.Duration(1000) * time.Millisecond)
	}
}
func EnviarMemoria[tipoPaquete any](paquete tipoPaquete, destino string) bool {

	ip := Config.IpMemory
	port := Config.PortMemory
	for {
		if commons.Handshake(ip, port) {
			body, err := json.Marshal(paquete)
			if err != nil {
				log.Printf("Error al formatear el paquete: %s", err.Error())
			}

			url := fmt.Sprintf("http://%s:%d/%s", ip, port, destino)
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
			if err != nil {
				log.Printf("Error enviando paquete a ip:%s puerto:%d", ip, port)
			}
			log.Printf("Respuesta sobre el paquete enviado: %s", resp.Status)

			if resp.Status == "200 OK" {
				return true
			} else {
				return false
			}
		}
		log.Println("Handshake cpu-memoria fallido")
		time.Sleep(time.Duration(1000) * time.Millisecond)
	}
}

func LeerDeMemoria(direccionFisica uint32) (uint32, error) {
	// FALTA IMPLEMENTAR
	return 0, nil
}

func EscribirMemoria(direccionFisica uint32, valor uint32) error {
	// FALTA IMPLEMENTAR
	return nil
}

func MMU(desplazamiento uint32, base uint32, limite uint32) uint32 {

	dirFisica := base + desplazamiento

	if dirFisica > limite {

		println("Segmentation fault")
		return 0
	}

	return dirFisica
}

/*
// ------------- Logs Minimos y Obligatorios --------------\\

// MOTIVOS: "syscall" -- "crearProc" -- "crearHilo" -- "bloq" -- "finIO" -- "finQuantum" -- "finProc" --  "finHilo"
// __________ syscall y bloq tiene param string
func LogMin(motivo string, pidInt int, tidInt int, param string) {
	pid := strconv.Itoa(pidInt)
	var str string
	if motivo == "finProc" {
		str = "## Finaliza el proceso " + pid
	} else {
		tid := strconv.Itoa(tidInt)
		str = "## (" + pid + ":" + tid + ") "
		switch motivo {
		case "syscall":
			str += "- Solicitó syscall: " + param
		case "crearProc":
			str += "Se crea el proceso - Estado: NEW"
		case "crearHilo":
			str += "Se crea el Hilo - Estado: Ready"
		case "bloq": // "Motivo de bloqueo"
			str += "- Bloqueado por: " + param // <PTHREAD_JOIN / MUTEX / IO / DUMP_MEMORY>
		case "finIO":
			str += "Finalizó IO y pasa a READY"
		case "finQuantum":
			str += "- Desalojado por fin de Quantum"
		case "finHilo":
			str += "Finaliza el hilo"
		}
	}
	log.Println(str)
}
*/
