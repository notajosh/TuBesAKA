FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /out/aka .

FROM alpine:3.20
WORKDIR /app
RUN adduser -D -u 10001 app
COPY --from=build /out/aka ./aka
COPY web ./web
COPY StudentsPerformance.csv ./
USER app
EXPOSE 8080
CMD ["./aka", "-csv", "StudentsPerformance.csv", "-static", "web", "-addr", ":8080"]