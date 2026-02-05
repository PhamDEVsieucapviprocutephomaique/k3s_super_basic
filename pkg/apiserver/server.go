package apiserver

import (
	"myk3s/pkg/api"
	"myk3s/pkg/store"
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIServer struct {
    storage store.Store 
    router  *gin.Engine
}

func NewServer(s store.Store) *APIServer {
    r := gin.Default()
    server := &APIServer{
        storage: s,
        router:  r,
    }
    server.registerRoutes()
    return server
}

func (s *APIServer) registerRoutes() {
    podGroup := s.router.Group("/api/v1/pods")
    {
        podGroup.POST("", s.createPodHandler)
        podGroup.GET("", s.listPodsHandler)
        podGroup.GET("/:id", s.getPodHandler)
        podGroup.PUT("/:id", s.updatePodHandler)
        podGroup.DELETE("/:id", s.deletePodHandler)
    }

    nodeGroup := s.router.Group("/api/v1/nodes")
    {
        nodeGroup.POST("", s.saveNodeHandler)
        nodeGroup.GET("", s.listNodesHandler)
    }
}

func (s *APIServer) createPodHandler(c *gin.Context) {
    var pod api.POD
    if err := c.ShouldBindJSON(&pod); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    err := s.storage.Createpod(pod)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"message": "Success", "id": pod.ID})
}

func (s *APIServer) listPodsHandler(c *gin.Context) {
    pods, err := s.storage.Listpod()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, pods)
}

func (s *APIServer) getPodHandler(c *gin.Context) {
    id := c.Param("id")
    pod, err := s.storage.Getpod(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Pod not found"})
        return
    }
    c.JSON(http.StatusOK, pod)
}

func (s *APIServer) updatePodHandler(c *gin.Context) {
    var pod api.POD
    if err := c.ShouldBindJSON(&pod); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    pod.ID = c.Param("id")
    err := s.storage.Updatepod(pod)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "Updated"})
}

func (s *APIServer) deletePodHandler(c *gin.Context) {
    id := c.Param("id")
    if err := s.storage.Deletepod(id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}

func (s *APIServer) saveNodeHandler(c *gin.Context) {
    var node api.Node
    if err := c.ShouldBindJSON(&node); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := s.storage.Savenode(node); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "Node saved"})
}

func (s *APIServer) listNodesHandler(c *gin.Context) {
    nodes, err := s.storage.Listnode()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, nodes)
}

func (s *APIServer) Run(addr string) {
    s.router.Run(addr)
}