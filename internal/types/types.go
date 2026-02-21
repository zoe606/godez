package types

type PortEntry struct {
	Port    int
	PID     int
	Command string
	Group   string
	Uptime  string
}

type Group struct {
	Name    string
	Entries []PortEntry
}
