package main

import (
	"github.com/prateek-yadu/libvirt-http/connections"
	"github.com/prateek-yadu/libvirt-http/routes"
	"log"
)

func main() {
	connections.LibvirtConnect()
	log.Println("INFO: server running on: http://localhost:8765")
	routes.Run()
}
