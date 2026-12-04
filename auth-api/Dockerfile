FROM maven:3.9.9-eclipse-temurin-17 AS build
WORKDIR /app

COPY pom.xml .
RUN mvn dependency:go-offline -B

COPY src ./src
RUN mvn clean package -DskipTests

# Etapa 2: Imagen ligera de ejecución
FROM eclipse-temurin:17-jre-jammy
WORKDIR /app

COPY --from=build /app/target/auth-api-1.0.0.jar app.jar
RUN mkdir -p /data

ENV PORT=8001
ENV DB_PATH=/data/auth.db

EXPOSE 8001

CMD ["sh", "-c", "java -jar app.jar --server.port=${PORT}"]