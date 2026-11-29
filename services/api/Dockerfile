FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . ./
RUN go build -o /out/nexusai .

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/nexusai /nexusai
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/nexusai"]
