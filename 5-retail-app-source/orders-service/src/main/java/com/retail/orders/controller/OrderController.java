package com.retail.orders.controller;

import com.retail.orders.model.OrderRequest;
import io.micrometer.core.instrument.Counter;
import io.micrometer.core.instrument.MeterRegistry;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.UUID;
import java.util.Map;
import java.util.HashMap;

@RestController
@RequestMapping("/api/v1/orders")
public class OrderController {

    private final Counter orderSuccessCounter;
    private final Counter orderFailureCounter;

    // Micrometer metrics autowired natively into Spring boot metrics system
    public OrderController(MeterRegistry registry) {
        this.orderSuccessCounter = Counter.builder("retail_orders_success_total")
                .description("Total successfully created customer orders")
                .register(registry);
        this.orderFailureCounter = Counter.builder("retail_orders_failed_total")
                .description("Total orders rejected due to transactional failure")
                .register(registry);
    }

    @PostMapping
    public ResponseEntity<Map<String, Object>> createOrder(@RequestBody OrderRequest request) {
        Map<String, Object> response = new HashMap<>();
        
        if (request.getItems() == null || request.getItems().isEmpty()) {
            orderFailureCounter.increment();
            response.put("status", "REJECTED");
            response.put("reason", "Cart containing checkout elements cannot be empty");
            return new ResponseEntity<>(response, HttpStatus.BAD_REQUEST);
        }

        double finalOrderTotal = 0.0;
        for (OrderRequest.OrderItem item : request.getItems()) {
            finalOrderTotal += item.getUnitPrice() * item.getQuantity();
        }

        String targetOrderId = UUID.randomUUID().toString();
        orderSuccessCounter.increment();

        response.put("orderId", targetOrderId);
        response.put("userId", request.getUserId());
        response.put("totalAmount", finalOrderTotal);
        response.put("status", "CONFIRMED");

        return new ResponseEntity<>(response, HttpStatus.CREATED);
    }
}