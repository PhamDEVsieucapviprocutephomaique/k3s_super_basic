package main

import (
	"encoding/json"
	"log"
	"myk3s/pkg/api"
	"myk3s/pkg/kubelet"
	"net/http"
	"time"
)

const (
	apiServerURL = "http://localhost:8080/api/v1/pods"
	nodeName     = "node-01" 
)

func main() {

	nm, err := kubelet.NewNodeManager(nodeName)
	if err != nil {
		log.Fatalf("Không thể kết nối Docker: %v", err)
	} 

	log.Printf("Kubelet đang chạy trên node: %s...", nodeName)

	for {
		log.Println("Đang kiểm tra danh sách Pod từ API Server...")

		resp, err := http.Get(apiServerURL)
		if err != nil {
			log.Printf("Lỗi kết nối API Server: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		var pods []api.POD
		if err := json.NewDecoder(resp.Body).Decode(&pods); err != nil {
			log.Printf("Lỗi giải mã JSON: %v", err)
			resp.Body.Close()
			time.Sleep(5 * time.Second)
			continue
		}
		resp.Body.Close()


		for _, pod := range pods {

			if pod.SPEC.NODENAME == nodeName {
				err := nm.SyncPod(pod)
				if err != nil {
					log.Printf("Lỗi khi đồng bộ Pod %s: %v", pod.ID, err)
				}
			}
		}
		time.Sleep(5 * time.Second)
	}
}