package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type PaymentTx struct {
	OrderID     string  `json:"orderId"`
	Amount      float64 `json:"amount"`
	CardToken   string  `json:"cardToken"`
}

var (
	paymentDurationHistogram = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "payment_processing_duration_seconds",
			Help:    "Latency profile tracking third party gateway interactions.",
			Buckets: prometheus.LinearBuckets(0.1, 0.2, 5),
		},
		[]string{"gateway_status"},
	)
)

func init() {
	prometheus.MustRegister(paymentDurationHistogram)
}

func main() {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	r.POST("/api/v1/payments/charge", func(c *gin.Context) {
		startTime := time.Now()
		var tx PaymentTx

		if err := c.ShouldBindJSON(&tx); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload transaction format"})
			return
		}

		time.Sleep(150 * time.Millisecond)
		
		duration := time.Since(startTime).Seconds()
		paymentDurationHistogram.WithLabelValues("success").Observe(duration)

		c.JSON(http.StatusOK, gin.H{
			"transactionId": "TX-PAY-" + time.Now().Format("20060102150405"),
			"orderId":       tx.OrderID,
			"amountCharged": tx.Amount,
			"status":        "SUCCESSFUL",
		})
	})

	r.Run(":8080")
}