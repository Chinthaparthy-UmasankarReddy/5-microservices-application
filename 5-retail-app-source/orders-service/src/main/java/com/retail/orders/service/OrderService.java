package com.retail.orders.service;

import com.retail.orders.model.OrderRequest;
import com.retail.orders.model.OrderResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.UUID;

@Service
public class OrderService {

    private static final Logger logger = LoggerFactory.getLogger(OrderService.class);

    // CRITICAL PROD REQUIREMENT: Database atomicity
    // If an error pops up anywhere inside this method, all database writes roll back completely.
    @Transactional(rollbackFor = Exception.class)
    public OrderResponse createOrder(OrderRequest request) throws Exception {
        logger.info("Initializing inventory valuation checks for items count: {}", request.getItems().size());

        // 1. Simulate pulling item stock allocations (In real-world, you query your database or call catalog service)
        boolean hasStock = true; // Set up your boolean matching validation requirements
        if (!hasStock) {
            logger.warn("Inventory check failed: Requested items are currently out of stock.");
            return new OrderResponse("FAILED", "Stock baseline depleted. Checkout canceled.");
        }

        // 2. Generate a unique, unalterable tracking reference UUID token
        String generatedOrderId = "ORD-" + UUID.randomUUID().toString().substring(0, 8).toUpperCase();

        // 3. Persist order entity record parameters to the relational database table
        // e.g., orderRepository.save(new OrderEntity(generatedOrderId, request.getUserId()));
        
        logger.info("Order entity record committed successfully to the database ledger. ID: {}", generatedOrderId);
        
        return new OrderResponse("SUCCESS", generatedOrderId);
    }
}