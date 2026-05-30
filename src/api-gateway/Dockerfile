# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS shortener-client
WORKDIR /workspace

RUN apt-get update \
    && apt-get install -y --no-install-recommends openjdk-17-jre-headless \
    && rm -rf /var/lib/apt/lists/*

COPY openapitools.json ./
COPY contracts/openapi/shortener.yaml contracts/openapi/shortener.yaml

RUN npx --yes @openapitools/openapi-generator-cli@2.13.5 generate \
    -i contracts/openapi/shortener.yaml \
    -g java \
    -o src/api-gateway/build/generated/openapi/shortener \
    --additional-properties "apiPackage=com.github.delciogio.apigateway.infrastructure.generated.shortener_client.api,modelPackage=com.github.delciogio.apigateway.infrastructure.generated.shortener_client.model,invokerPackage=com.github.delciogio.apigateway.infrastructure.generated.shortener_client"

FROM eclipse-temurin:17-jdk-jammy AS build
WORKDIR /workspace/src/api-gateway

COPY src/api-gateway/gradlew src/api-gateway/gradlew.bat src/api-gateway/settings.gradle src/api-gateway/build.gradle ./
COPY src/api-gateway/gradle ./gradle
COPY src/api-gateway/src ./src
COPY --from=shortener-client /workspace/src/api-gateway/build/generated/openapi/shortener ./build/generated/openapi/shortener

RUN chmod +x ./gradlew && ./gradlew --no-daemon bootJar

FROM eclipse-temurin:17-jre-jammy AS runtime
WORKDIR /app

COPY --from=build /workspace/src/api-gateway/build/libs/*.jar app.jar

EXPOSE 8080

ENTRYPOINT ["java", "-jar", "/app/app.jar"]
