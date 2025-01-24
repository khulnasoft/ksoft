# syntax=docker/dockerfile:1

FROM alpine:latest

RUN <<SCRIPT
apk update
apk add --no-cache \
        git \
        nano \
        openssh
SCRIPT

COPY ksoft_*.apk /tmp/
RUN apk add --allow-untrusted /tmp/ksoft_*.apk

CMD ["ksoft"]
