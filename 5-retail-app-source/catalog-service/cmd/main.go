package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Product struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Status   string  `json:"status"`
}

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "catalog_http_requests_total",
			Help: "Total number of HTTP requests hitting the catalog service.",
		},
		[]string{"path", "status"},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
}

func main() {
	r := gin.New()
	r.Use(gin.Recovery())

	products := []Product{
		{"PROD-001", "Premium Wireless Headphones", "Electronics", 8999.00, "In Stock"},
		{"PROD-002", "Ergonomic Mechanical Keyboard", "Electronics", 4499.00, "In Stock"},
		{"PROD-003", "Ergonomic Wireless Mouse", "Electronics", 2199.00, "Low Stock"},
		{"PROD-004", "4K Ultra-HD Smart Monitor 27\"", "Electronics", 24999.00, "In Stock"},
		{"PROD-005", "Dual-Device Fast Charging Dock", "Electronics", 1799.00, "Out of Stock"},
		{"PROD-006", "Smart Fitness Band", "Wearables", 3299.00, "In Stock"},
		{"PROD-007", "Active Noise-Cancelling Earbuds", "Wearables", 5999.00, "In Stock"},
		{"PROD-008", "Minimalist Water-Resistant Backpack", "Apparel", 2499.00, "In Stock"},
		{"PROD-009", "Premium Leather Wallet", "Apparel", 1299.00, "In Stock"},
		{"PROD-010", "Polarized Sports Sunglasses", "Apparel", 1850.00, "In Stock"},
		{"PROD-011", "Stainless Steel Insulated Flask", "Home & Kitchen", 1199.00, "In Stock"},
		{"PROD-012", "Smart LED Desk Lamp", "Home & Kitchen", 2799.00, "In Stock"},
		{"PROD-013", "High-Density Yoga Mat", "Fitness", 999.00, "In Stock"},
		{"PROD-014", "Adjustable Dumbbell Pair (20kg)", "Fitness", 6499.00, "Low Stock"},
		{"PROD-015", "Automated Espresso & Coffee Machine", "Home & Kitchen", 34999.00, "In Stock"},
	}

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	r.GET("/api/v1/products", func(c *gin.Context) {
		httpRequestsTotal.WithLabelValues("/api/v1/products", "200").Inc()
		c.JSON(http.StatusOK, products)
	})

	r.GET("/api/v1/products/:id", func(c *gin.Context) {
		id := c.Param("id")
		for _, p := range products {
			if p.ID == id {
				httpRequestsTotal.WithLabelValues("/api/v1/products/:id", "200").Inc()
				c.JSON(http.StatusOK, p)
				return
			}
		}
		httpRequestsTotal.WithLabelValues("/api/v1/products/:id", "404").Inc()
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
	})

	r.Run(":8080")
}