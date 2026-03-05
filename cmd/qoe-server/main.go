package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/netprofile/qoe-go-server/pkg/server"
	"go.uber.org/zap"
)

func main() {
	// Command line flags
	host := flag.String("host", "0.0.0.0", "Host address to bind to")
	port := flag.String("port", "3000", "Port to listen on")
	serverID := flag.String("server-id", "", "Server identifier")
	location := flag.String("location", "", "Server location description")
	debug := flag.Bool("debug", false, "Enable debug mode")
	flag.Parse()

	// Set environment variables from flags (for handlers to use)
	if *serverID != "" {
		os.Setenv("SERVER_ID", *serverID)
	}
	if *location != "" {
		os.Setenv("SERVER_LOCATION", *location)
	}

	// Check environment variables if flags not set
	if os.Getenv("HTTP_PORT") != "" && *port == "3000" {
		*port = os.Getenv("HTTP_PORT")
	}
	if os.Getenv("SERVER_ID") == "" {
		os.Setenv("SERVER_ID", "local")
	}
	if os.Getenv("SERVER_LOCATION") == "" {
		os.Setenv("SERVER_LOCATION", "Local Server")
	}

	// Initialize logger
	var logger *zap.Logger
	if *debug {
		logger, _ = zap.NewDevelopment()
		gin.SetMode(gin.DebugMode)
	} else {
		logger, _ = zap.NewProduction()
		gin.SetMode(gin.ReleaseMode)
	}
	defer logger.Sync()

	// Create Gin router
	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "X-Server-Timing")
		c.Writer.Header().Set("Timing-Allow-Origin", "*")

		if c.Request.Method == "OPTIONS" {
			c.Writer.Header().Set("Access-Control-Max-Age", "86400")
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Register HTTP handlers
	router.GET("/__down", server.HandleDownload)
	router.POST("/__up", server.HandleUpload)
	router.GET("/__latency", server.HandleLatency)
	router.GET("/__info", server.HandleInfo)
	router.GET("/__health", server.HandleHealth)

	// WebSocket signaling endpoint
	router.GET("/signaling", server.HandleSignaling)

	// Serve web frontend
	router.Static("/web", "./web")

	router.GET("/", func(c *gin.Context) {
		c.File("./web/index.html")
	})

	// Build address
	addr := fmt.Sprintf("%s:%s", *host, *port)

	// Print startup information
	logger.Info("Starting QOE Server",
		zap.String("address", addr),
		zap.String("server_id", os.Getenv("SERVER_ID")),
		zap.String("location", os.Getenv("SERVER_LOCATION")),
		zap.Bool("debug", *debug),
	)

	fmt.Printf("\n")
	fmt.Printf("=== QOE Server Starting ===\n")
	fmt.Printf("Address:    %s\n", addr)
	fmt.Printf("Server ID:  %s\n", os.Getenv("SERVER_ID"))
	fmt.Printf("Location:   %s\n", os.Getenv("SERVER_LOCATION"))
	fmt.Printf("\n")
	fmt.Printf("Web Interface:\n")
	fmt.Printf("  Frontend:  http://%s/\n", addr)
	fmt.Printf("\n")
	fmt.Printf("API Endpoints:\n")
	fmt.Printf("  Download:  http://%s/__down?bytes=1000000\n", addr)
	fmt.Printf("  Upload:    http://%s/__up\n", addr)
	fmt.Printf("  Latency:   http://%s/__latency\n", addr)
	fmt.Printf("  Info:      http://%s/__info\n", addr)
	fmt.Printf("  Health:    http://%s/__health\n", addr)
	fmt.Printf("  Signaling: ws://%s/signaling\n", addr)
	fmt.Printf("\n")
	fmt.Printf("Press Ctrl+C to stop\n")
	fmt.Printf("\n")

	// Start server
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
