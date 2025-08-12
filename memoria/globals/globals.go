package globals

import "sync"

type ModuleConfig struct {
	Port            int    `json:"port"`
	IpMemory        string `json:"ip_memory"`
	PortMemory      int    `json:"port_memory"`
	MountDir        string `json:"mount_dir"`
	BlockSize       int    `json:"block_size"`
	BlockCount      int    `json:"block_count"`
	BlockAccesDelay int    `json:"block_access_delay"`
	LogLevel        string `json:"log_level"`
	InstructionPath string `json:"instruction_path"`
	ResponseDelay   int    `json:"response_delay"`
}

var Config *ModuleConfig

type ContentFile struct {
	mutex            sync.Mutex
	InstruccionesPCB map[int][]string
}
