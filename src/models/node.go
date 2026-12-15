package models

type Node struct {
	ID        string `json:"id"`
	Hostname  string `json:"hostname"`
	IpAddress string `json:"ip_address"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updated_at"`
}

type DetectedPeer struct {
	ID         string `json:"id"`
	Hostname   string `json:"hostname"`
	Username   string `json:"username"`
	OS         string `json:"os"`
	LastSeen   string `json:"last_seen"`
	Online     bool   `json:"online"`
	Registrado bool   `json:"registrado"`
}
