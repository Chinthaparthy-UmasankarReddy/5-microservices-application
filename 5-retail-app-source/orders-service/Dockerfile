# Stage 1: Build Jar
FROM maven:3.9-eclipse-temurin-17-alpine AS builder
WORKDIR /app
COPY pom.xml .
RUN mvn dependency:go-offline
COPY src ./src
RUN mvn clean package -DskipTests

# Stage 2: Runtime Environment
FROM eclipse-temurin:17-jre-alpine
WORKDIR /app
RUN addgroup -S devopsgroup && adduser -S devopsuser -G devopsgroup
COPY --from=builder /app/target/*.jar app.jar
USER devopsuser
EXPOSE 8080
ENTRYPOINT ["java", "-jar", "app.jar"]