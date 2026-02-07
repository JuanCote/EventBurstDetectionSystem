FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN go build -o /bin/generator ./main.go

FROM alpine:3.19
COPY --from=build /bin/generator /bin/generator
ENTRYPOINT ["/bin/generator"]
