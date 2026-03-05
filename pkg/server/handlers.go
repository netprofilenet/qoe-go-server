package server

import (
	"crypto/rand"
	"io"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const downloadBufferSize = 10 * 1024 * 1024 // 10 MB

var (
	downloadBuffer   []byte
	downloadBufferMu sync.RWMutex
)

func init() {
	downloadBuffer = make([]byte, downloadBufferSize)
	rand.Read(downloadBuffer) // one-time; fills 10 MB from /dev/urandom
}

// HandleDownload serves random data for download testing.
// Data is copied from a pre-generated 10 MB buffer to avoid per-request
// crypto/rand overhead (which can be 10–20 s for 100 MB on some systems).
func HandleDownload(c *gin.Context) {
	// Parse size parameter (default 1MB, max 250MB)
	bytesStr := c.DefaultQuery("bytes", "1000000")
	size, err := strconv.ParseUint(bytesStr, 10, 64)
	if err != nil || size > 250_000_000 {
		size = 1_000_000
	}

	downloadBufferMu.RLock()
	buf := downloadBuffer
	downloadBufferMu.RUnlock()

	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Length", strconv.FormatUint(size, 10))
	c.Header("Cache-Control", "no-store")
	c.Header("X-Server-Timing", "0")
	c.Writer.WriteHeader(http.StatusOK)

	// Write large slices directly from the pre-allocated buffer.
	// bufio.Writer bypasses its 4KB internal buffer when the input
	// exceeds the buffer size, writing directly to the TCP socket.
	remaining := int64(size)
	for remaining > 0 {
		offset := int64(size) - remaining
		bufOffset := int(offset % int64(len(buf)))
		chunk := int64(len(buf)) - int64(bufOffset)
		if chunk > remaining {
			chunk = remaining
		}
		n, werr := c.Writer.Write(buf[bufOffset : bufOffset+int(chunk)])
		remaining -= int64(n)
		if werr != nil {
			break
		}
	}
}

// HandleUpload receives upload data
func HandleUpload(c *gin.Context) {
	start := time.Now()

	buf := make([]byte, 10*1024*1024) // 10 MB working buffer
	n, err := io.CopyBuffer(io.Discard, c.Request.Body, buf)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	processingTime := time.Since(start).Microseconds()
	c.Header("X-Server-Timing", strconv.FormatInt(processingTime, 10))
	c.JSON(http.StatusOK, gin.H{"bytes_received": n})
}

// HandleLatency responds to latency probes
func HandleLatency(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}

// HandleInfo returns server information
func HandleInfo(c *gin.Context) {
	serverID := os.Getenv("SERVER_ID")
	if serverID == "" {
		serverID = "unknown"
	}

	location := os.Getenv("SERVER_LOCATION")
	if location == "" {
		location = "Unknown"
	}

	c.JSON(http.StatusOK, gin.H{
		"version":   "1.0.0",
		"server_id": serverID,
		"location":  location,
	})
}

// HandleHealth returns health status
func HandleHealth(c *gin.Context) {
	c.String(http.StatusOK, "ok")
}
