package ports

var WellKnownPorts = map[int]string {
	80:  "HTTP",
	443: "HTTPS",
	21:  "FTP",
	22:  "SSH",
	25:  "SMTP",
	53:  "DNS",
	110: "POP3",
	143: "IMAP",
	3389: "RDP",
	3306: "MySQL",
	5432: "PostgreSQL",
	6379: "Redis",
	27017: "MongoDB",
	8080: "http-alt",
	8443: "https-alt",
}

func Name(port int) string {
	if name, ok := WellKnownPorts[port]; ok {
		return name
	}
	return "Unknown"
}