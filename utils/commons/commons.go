package commons

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/utils/configs"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

// w envia una respuesta HTTP al cliente
// r contiene la solicitud enviada por el cliente (body, headers)
func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	var mensaje Mensaje

	// Decodifica r y la guarda en mensaje
	err := DecodificarJSON(w, r, &mensaje)
	if err != nil {
		return
	}

	log.Printf("Mensaje recibido %+v\n", mensaje)

	w.WriteHeader(http.StatusOK)

	// w.Write devuelve el número de bytes escritos y un error,
	// acá las ignoramos (_, _) porque no las necesitamos.
	_, _ = w.Write([]byte("Mensaje recibido"))
}

// Decodifica r y la guarda en requestStruct. Si hay error devuelve != nil
func DecodificarJSON(w http.ResponseWriter, r *http.Request, requestStruct interface{}) error {
	err := json.NewDecoder(r.Body).Decode(requestStruct)

	if err != nil {
		log.Printf("Error al decodificar JSON: %s\n", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("Error al decodificar JSON"))
	}
	return err
}

func EnviarMensaje(ip string, puerto int, mensajeTxt string) {

	for {
		if Handshake(ip, puerto) {
			mensaje := Mensaje{Mensaje: mensajeTxt}
			body, err := json.Marshal(mensaje)
			if err != nil {
				log.Printf("error codificando mensaje: %s", err.Error())
			}

			url := fmt.Sprintf("http://%s:%d/mensaje", ip, puerto)
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
			if err != nil {
				log.Printf("error enviando mensaje a ip:%s puerto:%d", ip, puerto)
			}

			log.Printf("respuesta del servidor: %s", resp.Status)

			break //funcionó el handshake
		}

		log.Println("Handshake fallido, esperamos 3 segundos")
		time.Sleep(3 * time.Second)
	}

}

func LevantarServidor(port string, mux http.Handler, wg *sync.WaitGroup) {
	wg.Add(1)
	var err = http.ListenAndServe(port, mux)
	if err != nil {
		wg.Done()
		panic(err)
	}
}

// HANDSHAKE: Se envia un PING Antes de enviar cualquier mensaje al modulo
// si este responde ("PONG"), se procede a enviar el mensaje
func Handshake(ip string, puerto int) bool {
	url := fmt.Sprintf("http://%s:%d/handshake", ip, puerto)
	resp, err := http.Get(url) // Intentamos conectarnos al servidor.
	if err != nil {
		log.Printf("No se pudo conectar al servidor para handshake: %s", err.Error())
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		log.Println("Handshake exitoso con el servidor")
		return true
	}

	log.Printf("El servidor respondió con un estado inesperado: %d", resp.StatusCode)
	return false
}

func HandshakeHandler(w http.ResponseWriter, r *http.Request) {
	// Si el método no es GET, devolvemos un error.
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Respondemos con OK para indicar que estamos listos.
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Servidor listo"))
}

func InstanciarPaths[ConfigStruct any]() *ConfigStruct {

	// Recibe Path relativo
	path, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	// Recorta la ultima seccion del path, obteniendo el modulo que esta instanciando
	slice := strings.Split(path, "/")
	module := slice[len(slice)-1]

	// Configura la dir donde se guardan los logs
	logs.ConfigurarLogger(filepath.Join(path, module+".log"))

	// IniciarConfiguracion: carga config del .json
	globals := configs.IniciarConfiguracion(filepath.Join(path, "config.json"), new(ConfigStruct)).(*ConfigStruct)
	if globals == nil {
		log.Fatalln("Error al cargar la configuración de " + module)
	}
	return globals
}

func StrToInt(str string) int {
	x, err := strconv.Atoi(str)
	if err != nil {
		log.Fatal(err)
	}
	return x
}
