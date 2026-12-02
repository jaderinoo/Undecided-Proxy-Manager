package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"

	"upm-backend/internal/models"
	"upm-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type proxyStatusResult struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

// CheckProxies probes each proxy target and stores active or error.
// Proxies marked inactive are skipped so a disabled site stays disabled.
func CheckProxies(c *gin.Context) {
	if dbService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database service not initialized"})
		return
	}

	proxies, err := dbService.GetProxies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch proxies: " + err.Error()})
		return
	}

	results := make([]proxyStatusResult, len(proxies))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)

	for i, proxy := range proxies {
		if proxy.Status == "inactive" {
			results[i] = proxyStatusResult{ID: proxy.ID, Status: "inactive"}
			continue
		}
		wg.Add(1)
		go func(i int, proxy models.Proxy) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			status := "active"
			if !services.TargetReachable(proxy.TargetURL) {
				status = "error"
			}
			results[i] = proxyStatusResult{ID: proxy.ID, Status: status}
		}(i, proxy)
	}
	wg.Wait()

	for i, proxy := range proxies {
		if proxy.Status == "inactive" || results[i].Status == proxy.Status {
			continue
		}
		if err := dbService.UpdateProxyStatus(proxy.ID, results[i].Status); err != nil {
			fmt.Printf("Failed to store status for proxy %d: %v\n", proxy.ID, err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

// GetProxyErrors returns a few recent nginx error-log lines for one site.
func GetProxyErrors(c *gin.Context) {
	if dbService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database service not initialized"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid proxy ID"})
		return
	}

	proxy, err := dbService.GetProxy(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Proxy not found"})
		return
	}

	nginx := GetNginxService()
	if nginx == nil || nginx.ContainerName == "" {
		c.JSON(http.StatusOK, gin.H{
			"data":  []services.NginxErrorLine{},
			"error": "Nginx container is not configured",
		})
		return
	}

	lines, err := services.TailNginxErrors(nginx.ContainerName, proxy.Domain, 8)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"data":  []services.NginxErrorLine{},
			"error": "Could not read the nginx error log",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": lines})
}
