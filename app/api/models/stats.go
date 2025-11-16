package models

type SystemStats struct {
	NumGoroutine int
	NumCPU       int
	TotalMemory  uint64
	FreeMemory   uint64
	DiskUsage    string
	Uptime       string
}

type ServiceStatus struct {
	Service string
	Status  string
}
