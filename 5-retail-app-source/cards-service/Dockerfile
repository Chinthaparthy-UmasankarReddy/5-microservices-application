FROM node:20-alpine
WORKDIR /app
COPY package*.json tsconfig.json ./
RUN npm ci
COPY . .
EXPOSE 8083
CMD ["npm", "run", "dev"]