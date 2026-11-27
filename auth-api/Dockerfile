FROM maven:3.9-eclipse-temurin-17
WORKDIR /app
COPY pom.xml .
COPY src ./src
RUN mvn -B -q package dependency:copy-dependencies && mkdir -p /data
ENV DB_PATH=/data/auth.db
EXPOSE 8001
CMD ["java", "-cp", "target/classes:target/dependency/*", "AuthApi"]
