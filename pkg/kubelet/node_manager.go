package kubelet

import (
	"context"
	"fmt"
	"io"
	"log"
	"myk3s/pkg/api"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

type NodeManager struct {
	dockerCli *client.Client
	nodeName  string
}

func NewNodeManager(nodeName string) (*NodeManager, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &NodeManager{
		dockerCli: cli,
		nodeName:  nodeName,
	}, nil
}

func (m *NodeManager) SyncPod(pod api.POD) error {
	ctx := context.Background()

	for _, containerSpec := range pod.SPEC.CONTAINERS {
		containerName := fmt.Sprintf("%s-%s", pod.ID, containerSpec.NAME)


		exists, err := m.containerExists(ctx, containerName)
		if err != nil {
			return err
		}

		if !exists {
			out, err := m.dockerCli.ImagePull(ctx, containerSpec.IMAGE, types.ImagePullOptions{})
            if err != nil {
                log.Printf("Lỗi khi pull image %s: %v", containerSpec.IMAGE, err)
            } else {
                defer out.Close()
                io.Copy(io.Discard, out) // Đợi cho đến khi tải xong hoàn toàn
            }
			log.Printf("Đang tạo container: %s từ image: %s", containerName, containerSpec.IMAGE)
			
			// Cấu hình Port mapping, đoạn mạng chat gpt , chưa đủ trình để hiểu, cần học thêm.
			portBindings := nat.PortMap{}
			exposedPorts := nat.PortSet{}
			for _, p := range containerSpec.PORTS {
				port := nat.Port(p + "/tcp")
				exposedPorts[port] = struct{}{}
				portBindings[port] = []nat.PortBinding{{HostIP: "0.0.0.0", HostPort: p}}
			}

			resp, err := m.dockerCli.ContainerCreate(ctx, &container.Config{
				Image:        containerSpec.IMAGE,
				Cmd:          containerSpec.CMD,
				ExposedPorts: exposedPorts,
			}, &container.HostConfig{
				PortBindings: portBindings,
			}, nil, nil, containerName)
			if err != nil {
				return err
			}

			if err := m.dockerCli.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
				return err
			}
			log.Printf("Container %s đã chạy!", containerName)
		}
	}
	return nil
}

func (m *NodeManager) containerExists(ctx context.Context, name string) (bool, error) {
	containers, err := m.dockerCli.ContainerList(ctx, types.ContainerListOptions{All: true})
	if err != nil {
		return false, err
	}
	for _, c := range containers {
		for _, n := range c.Names {
			if n == "/"+name {
				return true, nil
			}
		}
	}
	return false, nil
}

func (m *NodeManager) CleanupPod(pod api.POD) error {
	ctx := context.Background()
	for _, containerSpec := range pod.SPEC.CONTAINERS {
		containerName := fmt.Sprintf("%s-%s", pod.ID, containerSpec.NAME)
		err := m.dockerCli.ContainerRemove(ctx, containerName, types.ContainerRemoveOptions{Force: true})
		if err != nil {
			return err
		}
	}
	return nil
}