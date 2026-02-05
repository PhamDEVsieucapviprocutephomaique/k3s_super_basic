package store

import (
	"database/sql"
	"encoding/json"
	"myk3s/pkg/api"

	_ "github.com/mattn/go-sqlite3"
)

type SqliteStore struct {
    db *sql.DB
}

func NewSqliteStore(dbPath string) (*SqliteStore, error) {
    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        return nil, err
    }
    query := `
    CREATE TABLE IF NOT EXISTS pods (
        id TEXT PRIMARY KEY,
        data TEXT
    );
    CREATE TABLE IF NOT EXISTS nodes (
        id TEXT PRIMARY KEY,
        data TEXT
    );`
    
    if _, err := db.Exec(query); err != nil {
        return nil, err
    }
    return &SqliteStore{db: db}, nil
}


func (s *SqliteStore) Createpod(pod api.POD) error {
    jsonData, err := json.Marshal(pod)
    if err != nil {
        return err
    }
    _, err = s.db.Exec("INSERT INTO pods (id, data) VALUES (?, ?)", pod.ID, string(jsonData))
    if err != nil {
        return err
    }
    return nil
}

func (s *SqliteStore) Updatepod(pod api.POD) error {
    jsonData, err := json.Marshal(pod)
    if err != nil {
        return err
    }
    _, err = s.db.Exec("UPDATE pods SET data = ? WHERE id = ?", string(jsonData), pod.ID)
    if err != nil {
        return err
    }
    return nil
}

func (s *SqliteStore) Getpod(id string) (*api.POD, error) {
    var jsonData string
    err := s.db.QueryRow("SELECT data FROM pods WHERE id = ?", id).Scan(&jsonData)
    if err != nil {
        return nil, err
    }

    var pod api.POD
    if err := json.Unmarshal([]byte(jsonData), &pod); err != nil {
        return nil, err
    }
    return &pod, nil
}


func (s *SqliteStore) Listpod() ([]api.POD, error) {
    rows, err := s.db.Query("SELECT data FROM pods")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var pods []api.POD
    for rows.Next() {
        var jsonData string
        rows.Scan(&jsonData)
        var pod api.POD
        json.Unmarshal([]byte(jsonData), &pod)
        pods = append(pods, pod)
    }
    return pods, nil
}

func (s *SqliteStore) Deletepod(id string) error {
    _, err := s.db.Exec("DELETE FROM pods WHERE id = ?", id)
    return err
}

func (s *SqliteStore) Savenode(node api.Node) error {
    jsonData, err := json.Marshal(node)
    if err != nil {
        return err
    }

    _, err = s.db.Exec("INSERT OR REPLACE INTO nodes (id, data) VALUES (?, ?)", node.ID, string(jsonData))
    return err
}


func (s *SqliteStore) Listnode() ([]api.Node, error) {
    rows, err := s.db.Query("SELECT data FROM nodes")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var nodes []api.Node
    for rows.Next() {
        var jsonData string
        rows.Scan(&jsonData)
        var node api.Node
        json.Unmarshal([]byte(jsonData), &node)
        nodes = append(nodes, node)
    }
    return nodes, nil
}