package main

import (
	"github.com/prateek-yadu/libvirt-http/connections"
	"github.com/prateek-yadu/libvirt-http/db"
	"github.com/prateek-yadu/libvirt-http/queues"
	"github.com/prateek-yadu/libvirt-http/routes"
	"github.com/prateek-yadu/libvirt-http/workers"
	"log"
)

func main() {
	db.DBInit()
	connections.LibvirtConnect()
	go workers.RunWorker(queues.GetQueueAddr())
	log.Println("INFO: server running on: http://localhost:8765")
	routes.Run()
}
