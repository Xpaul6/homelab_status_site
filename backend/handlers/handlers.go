package handlers

import (
	"dash_backend/models"
	"dash_backend/services"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var probeClient = &http.Client{
	Timeout:       1500 * time.Millisecond,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func MCStatusHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		address := ctx.Param("address")

		resp, err := probeClient.Get(fmt.Sprintf("https://api.mcstatus.io/v2/status/java/%s", address))
		if err != nil {
			log.Print(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to fetch server status: %s", err.Error())})
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusServiceUnavailable {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Data API unavalible"})
			return
		}

		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		body := models.MCInfo{}
		if err := json.Unmarshal(bodyBytes, &body); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Incompatible data structure"})
			return
		}
		ctx.JSON(http.StatusOK, body)
	}
}

func WebsiteStatusHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		address := ctx.Query("address")
		resp, err := probeClient.Get(address)
		if err != nil && resp.StatusCode >= 500 {
			ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": fmt.Sprintf("Cannot reach %s", address)})
			return
		}
		defer resp.Body.Close()
		ctx.Status(http.StatusOK)
	}
}

func SysInfoHandler(m *sync.Mutex) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		info, err := services.GetSysInfo(m)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to get system metrics"})
			return
		}
		ctx.JSON(http.StatusOK, info)
	}
}
