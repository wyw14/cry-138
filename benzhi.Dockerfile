FROM golang:1.26.2
ENV GOPROXY=off GOSUMDB=off
WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /usr/local/bin/h2flow ./cmd/h2flow
EXPOSE 8080
CMD ["/usr/local/bin/h2flow"]
