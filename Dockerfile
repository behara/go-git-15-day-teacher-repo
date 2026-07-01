FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/taskflow ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/taskflow /taskflow
EXPOSE 8080
ENTRYPOINT ["/taskflow"]
