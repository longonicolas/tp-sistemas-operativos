package globals

// ModuleConfig contiene la configuración del módulo File System.
type ModuleConfig struct {
	IpMemory         string `json:"ip_memory"`          // IP del módulo de Memoria
	PortMemory       int    `json:"port_memory"`        // Puerto del módulo de Memoria
	MountDir         string `json:"mount_dir"`          // Directorio donde se montan los archivos del FS
	BlockSize        int    `json:"block_size"`         // Tamaño de los bloques del FS en bytes
	BlockCount       int    `json:"block_count"`        // Cantidad total de bloques del FS
	BlockAccessDelay int    `json:"block_access_delay"` // Retardo en milisegundos para el acceso a los bloques
	Port             int    `json:"port"`               // Puerto en el cual el FS escucha las conexiones
	Name             string // Nombre del módulo, se puede establecer dinámicamente
}

// Constantes generales utilizadas en el File System.
const (
// Puedes agregar más constantes según sea necesario.
)

// Config es una variable global que almacena la configuración del módulo File System.
var Config *ModuleConfig

// Otras estructuras globales y variables que necesites
// Ejemplo: Información sobre los archivos que se estén gestionando
type FileInfo struct {
	IndexBlock int `json:"index_block"` // Número de bloque que corresponde al bloque de índices
	Size       int `json:"size"`        // Tamaño del archivo en bytes
}

// Puedes definir más variables globales según sea necesario
