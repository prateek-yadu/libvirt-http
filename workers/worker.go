package workers

import (
	"container/list"
	"fmt"
	"github.com/prateek-yadu/libvirt-http/connections"
	"github.com/prateek-yadu/libvirt-http/db"
	"github.com/prateek-yadu/libvirt-http/models"
	"github.com/prateek-yadu/libvirt-http/queues"
	"github.com/prateek-yadu/libvirt-http/types"
	"libvirt.org/go/libvirt"
	"log"
)

func RunWorker(queueAddr *list.List) {

	conn := connections.Ptr
	queue := queueAddr

	for {
		front := queue.Front()

		if front != nil {
			// check operation type
			operation := front.Value.(*models.Operation)

			db.UpdateOperationStatus(operation.Id, types.OPERATION_STATUS_RUNNING)

			switch operation.Type {
			case types.START_INSTANCE_OPERATION:
				startDomain(conn, operation.Payload.(models.ChangeDomainStateModel).Domain, operation)
			case types.STOP_INSTANCE_OPERATION:
				stopDomain(conn, operation.Payload.(models.ChangeDomainStateModel).Domain, operation)
			case types.RESTART_INSTANCE_OPERATION:
				restartDomain(conn, operation.Payload.(models.ChangeDomainStateModel).Domain, operation)
			}

			queues.DeQueue()
			continue
		}
	}
}

func startDomain(ptr *models.LibvirtPtr, domainName string, operation *models.Operation) {

	// find domain
	conn := ptr.Conn

	dom, err := conn.LookupDomainByName(domainName)

	if dom == nil {
		fmt.Println("dom does not exists")
		return
	}

	if err != nil {
		// fail operation
		log.Println(err)
		dom.Free()

		db.UpdateOperationStatus(operation.Id, types.OPERATION_STATUS_FAILED)
		return
	}

	// start domain
	dom.Create()
	dom.Free()

	// update operation status to success
	db.UpdateOperationStatus(operation.Id, types.OPERATION_STATUS_COMPLETED)
}

func stopDomain(ptr *models.LibvirtPtr, domainName string, operation *models.Operation) {

	// find domain
	conn := ptr.Conn

	dom, err := conn.LookupDomainByName(domainName)

	if dom == nil {
		fmt.Println("dom does not exists")
		return
	}

	if err != nil {
		// fail operation
		log.Println(err)
		dom.Free()

		db.UpdateOperationStatus(operation.Id, types.OPERATION_STATUS_FAILED)
		return
	}

	forcefullShutdown := *operation.Payload.(models.ChangeDomainStateModel).Force

	// stop domain
	if forcefullShutdown {
		dom.DestroyFlags(libvirt.DOMAIN_DESTROY_DEFAULT)
	} else {
		dom.DestroyFlags(libvirt.DOMAIN_DESTROY_GRACEFUL)
	}

	defer dom.Free()

	// update operation status to success
	db.UpdateOperationStatus(operation.Id, types.OPERATION_STATUS_COMPLETED)
}

func restartDomain(ptr *models.LibvirtPtr, domainName string, operation *models.Operation) {

	// find domain
	conn := ptr.Conn

	dom, err := conn.LookupDomainByName(domainName)

	if dom == nil {
		fmt.Println("dom does not exists")
		return
	}

	if err != nil {
		// fail operation
		log.Println(err)
		dom.Free()

		db.UpdateOperationStatus(operation.Id, types.OPERATION_STATUS_FAILED)
		return
	}

	// reboot domain
	dom.Reboot(libvirt.DOMAIN_REBOOT_DEFAULT)

	defer dom.Free()

	// update operation status to success
	db.UpdateOperationStatus(operation.Id, types.OPERATION_STATUS_COMPLETED)
}
