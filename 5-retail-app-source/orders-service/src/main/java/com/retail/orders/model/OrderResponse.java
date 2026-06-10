package com.retail.orders.model;

public class OrderResponse {
    private String status;
    private String orderId;

    public OrderResponse(String status, String orderId) {
        this.status = status;
        this.orderId = orderId;
    }

    // Getters and Setters
    public String getStatus() { return status; }
    public void setStatus(String status) { this.status = status; }
    public String getOrderId() { return orderId; }
    public void setOrderId(String orderId) { this.orderId = orderId; }
}