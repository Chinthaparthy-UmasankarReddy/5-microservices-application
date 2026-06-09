FROM node:20-alpine
WORKDIR /app
COPY package.json ./
RUN npm install --quiet
COPY src ./src
USER node
EXPOSE 8080
CMD ["node", "src/index.js"]