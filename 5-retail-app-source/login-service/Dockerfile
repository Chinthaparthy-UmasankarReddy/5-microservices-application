# --- Multi-stage Build for Production Efficiency ---
# Stage 1: Build the TypeScript application
FROM node:20-alpine AS builder
WORKDIR /app
COPY package*.json tsconfig.json ./
RUN npm ci
COPY src/ ./src
RUN npm run build

# Stage 2: Run the compiled application in a lightweight runner image
FROM node:20-alpine
WORKDIR /app
COPY package*.json ./
# Install only production dependencies (ignores devDependencies like typescript/types)
RUN npm ci --only=production
COPY --from=builder /app/dist ./dist

# CRITICAL PROD FIX: Expose the correct application ports
# Set EXPOSE 8083 for cards, or EXPOSE 8080 for the login app
EXPOSE 8080 

CMD ["node", "dist/index.js"]