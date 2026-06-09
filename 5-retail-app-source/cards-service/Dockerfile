# --- Build Stage ---
FROM node:20-alpine AS builder
WORKDIR /app

# Copy dependency manifests first for build caching
COPY package*.json ./
RUN npm install

# Copy all source code files
COPY . .

# Compile TypeScript down to vanilla JavaScript
RUN npm run build 

# --- Run Stage ---
FROM node:20-alpine
WORKDIR /app

# Install ONLY production dependencies (wipes out dev dependencies)
COPY package*.json ./
RUN npm install --production

# Copy the compiled JavaScript code from the builder stage output directory
COPY --from=builder /app/dist ./dist

EXPOSE 8083

# Run the compiled plain JavaScript file
CMD ["node", "dist/index.js"]