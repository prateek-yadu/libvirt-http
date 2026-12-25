package connections

import (
	"github.com/prateek-yadu/libvirt-http/models"
	"libvirt.org/go/libvirt"
	"log"
)

var Ptr *models.LibvirtPtr

func LibvirtConnect() {
	conn, err := libvirt.NewConnect("qemu:///system")
	if err != nil {
		log.Println("ERR: Libvirt Connection Error")
		panic(err)
	}

	log.Println("INFO: Connected to libvirt API using url: qemu:///system")

	Ptr = &models.LibvirtPtr{Conn: conn}
}
