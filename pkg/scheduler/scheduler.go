package scheduler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Pod struct {
	ID   string `json:"id"`
	SPEC struct {
		NODENAME string `json:"nodename"`
	} `json:"spec"`
}

type Scheduler struct {
	ApiServerURL string
}

func NewScheduler(apiURL string) *Scheduler {
	return &Scheduler{ApiServerURL: apiURL}
}


func (s *Scheduler) Schedule(pod Pod) string {
	log.Printf("Đang tính toán chọn Node cho Pod: %s", pod.ID)
	return "node-01" 
}

func (s *Scheduler) Bind(pod Pod, nodeName string) error {
	pod.SPEC.NODENAME = nodeName
	jsonData, _ := json.Marshal(pod)

	req, err := http.NewRequest(http.MethodPost, s.ApiServerURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("API Server error: %d", resp.StatusCode)
	}
	return nil
}