FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod main.go inbox.go index.html ./
RUN CGO_ENABLED=0 go build -trimpath -o /api .
FROM scratch
COPY --from=build /api /api
USER 65532:65532
ENV SALMON_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/api"]
