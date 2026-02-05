package api

import (
	"time"
)

type POD struct{
	ID string `json:"id"`
	NAME string `json:"name"`
	NAMESPACE string `json:"namespace"`
	LABELS map[string]string `json:"labels"`
	SPEC PODSPEC `json:"spec"`
	STATUS PODSTATUS `json:"status"`
}

type PODSPEC struct{
	NODENAME string `json:"nodename"`
	CONTAINERS []CONTAINERS `json:"containers"`
}
type CONTAINERS struct {
	NAME string `json:"name"`
	IMAGE string `json:"image"`
	PORTS []string `json:"ports"`
	CMD []string `json:"cmd"`
}
type PODSTATUS struct {
	PHASE string `json:"phase"`
	PODIP string `json:"podip"`
	START time.Time `json:"start"`
}
//------------------- node-----------------//
type Node struct {
	ID        string            `json:"id"`
	NAME      string            `json:"name"`      
	IPADDRESS string            `json:"ip_address"`
	CAPACITY  map[string]string `json:"capacity"`  
	STATUS    string            `json:"status"`    
}


