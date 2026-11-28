FROM golang:latest AS builder
WORKDIR /root
COPY . .
RUN CGO_ENABLED=0 go build -o m-ui .


FROM debian:11-slim
RUN apt-get update && apt-get install -y --no-install-recommends -y ca-certificates \
    && apt-get clean && rm -rf /var/lib/apt/lists/* /tmp/* /var/tmp/*
WORKDIR /root
COPY --from=builder /root/m-ui /root/m-ui
RUN mkdir -p /root/bin
VOLUME [ "/etc/m-ui" ]
CMD [ "./m-ui" ]
