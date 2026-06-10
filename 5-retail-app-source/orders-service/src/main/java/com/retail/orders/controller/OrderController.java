package com.retail.orders.controller;

import com.retail.orders.model.OrderRequest;
import com.retail.orders.model.OrderResponse;
import com.retail.orders.service.OrderService;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import jakarta.validation.Valid;

@RestController
// REMOVED class-level @RequestMapping to allow root-level endpoints like /healthz
public class OrderController {

    private static final Logger logger = LoggerFactory.getLogger(OrderController.class);

    @Autowired
    private OrderService orderService;

    // FIX: Moved the full API prefix path directly onto the checkout endpoint mapping
    @PostMapping("/api/v1/orders/checkout")
    public ResponseEntity<OrderResponse> processCheckout(@Valid @RequestBody OrderRequest request) {
        logger.info("Received checkout request for user ID: {} via method: {}", request.getUserId(), request.getPaymentMethod());

        try {
            OrderResponse response = orderService.createOrder(request);
            if ("SUCCESS".equals(response.getStatus())) {
                return ResponseEntity.ok(response);
            } else {
                return ResponseEntity.status(HttpStatus.CONFLICT).body(response);
            }
        } catch (Exception e) {
            logger.error("Fatal exception during order creation processing loop. System aborting.", e);
            return ResponseEntity.status(HttpStatus.INTERNAL_SERVER_ERROR)
                    .body(new OrderResponse("SYSTEM_FAULT", "Order processing collapsed. Safe states retained."));
        }
    }

    // FIX: This endpoint is now truly mapped to the root path: http://localhost:8084/healthz
    @GetMapping("/healthz")
    public ResponseEntity<String> healthCheck() {
        return ResponseEntity.ok("{\"status\":\"UP\",\"service\":\"orders-service-app\"}");
    }
}