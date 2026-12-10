package models

type Operation struct {
	Id     string
	Type   string
	Status string
	Payload   any
}

type ChangeDomStateOperationPayload struct {
	Action string
	Force  *bool
	Domain string
}

type OperationStatus struct {
	Id     string
	Status string
}
