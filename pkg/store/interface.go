package store

import "myk3s/pkg/api"

type Store interface {
	Createpod(pod api.POD) error

	Updatepod(pod api.POD) error

	Getpod(id string) (*api.POD, error)

	Listpod() ([]api.POD,error)

	Deletepod(id string) error

	Savenode(node api.Node) error

	Listnode() ([]api.Node, error)

}