package com.retail.orders.model;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;
import java.util.List;

public class OrderRequest {
    @NotBlank(message = "User ID cannot be blank")
    private String userId;

    @NotEmpty(message = "Order basket cannot be empty")
    private List<String> items;

    @NotBlank(message = "Payment method selection is required")
    private String paymentMethod;

    private String tokenPayload;

    // Getters and Setters
    public String getUserId() { return userId; }
    public void setUserId(String userId) { this.userId = userId; }
    public List<String> getItems() { return items; }
    public void setItems(List<String> items) { this.items = items; }
    public String getPaymentMethod() { return paymentMethod; }
    public void setPaymentMethod(String paymentMethod) { this.paymentMethod = paymentMethod; }
    public String getTokenPayload() { return tokenPayload; }
    public void setTokenPayload(String tokenPayload) { this.tokenPayload = tokenPayload; }
}