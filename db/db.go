package db

import (
	"fmt"
	"github.com/prateek-yadu/libvirt-http/models"
	"github.com/prateek-yadu/libvirt-http/queues"
	"github.com/prateek-yadu/libvirt-http/types"
	"time"
)

var DBPtr *models.DBAddr

// init in-memory db
func DBInit() {
	db := make(map[string]*models.InMemoryDB)

	DBPtr = &models.DBAddr{DB: &db}
}

func Add(operationId string, operationType string, requestPayload models.ChangeDomainStateModel) {

	queues.EnQueue(operationId, operationType, requestPayload)

	// add in in-memory db
	db := DBPtr.DB

	(*db)[operationId] = &models.InMemoryDB{Domain: requestPayload.Domain, Type: operationType, CreatedAt: time.Now().Local().String(), UpdatedAt: time.Now().String(), Status: types.OPERATION_STATUS_PENDING, Err: nil}

}

func Remove() {
}

func Get(operationId string) *models.InMemoryDB {
	// add in in-memory db
	db := DBPtr.DB
	return (*db)[operationId]
}

func GetAll() {
	db := DBPtr.DB

	fmt.Println(*db)
}

func UpdateOperationStatus(id string, status string) {
	// check if operation exists

	db := DBPtr.DB
	operation, ok := (*db)[id]

	if ok {
		operation.UpdatedAt = time.Now().Local().String()
		operation.Status = status
	}

}
