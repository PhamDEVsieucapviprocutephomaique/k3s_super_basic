package main

import (
	"encoding/json"
	"log"
	"myk3s/pkg/scheduler"
	"net/http"
	"time"
)

const apiURL = "http://localhost:8080/api/v1/pods"

func main() {
	sched := scheduler.NewScheduler(apiURL)
	log.Println("Scheduler chuẩn K8s bắt đầu chạy...")

	for {
		resp, err := http.Get(apiURL)
		if err != nil {
			log.Printf("Lỗi kết nối API Server: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		var pods []scheduler.Pod
		json.NewDecoder(resp.Body).Decode(&pods)
		resp.Body.Close()

		for _, pod := range pods {
			if pod.SPEC.NODENAME == "" {
				node := sched.Schedule(pod)
				err := sched.Bind(pod, node)
				if err != nil {
					log.Printf("Lỗi Binding: %v", err)
				} else {
					log.Printf("Đã gán thành công %s -> %s", pod.ID, node)
				}
			}
		}

		time.Sleep(2 * time.Second)
	}
}