##
## STEP 1 - BUILD
##

# specify the base image to  be used for the application, alpine or ubuntu
FROM golang:1.25-alpine AS build

ARG PORT

ENV PORT=$PORT

# by default is 1 for alpine image
ENV CGO_ENABLED=0

# create a working directory inside the image
WORKDIR /app

RUN apk add --no-cache \
    build-base \
    pkgconf \
    cmake \
    git

# copy Go modules and dependencies to image
COPY . .

RUN go mod tidy

# compile application
RUN go build -o /binary

##
## STEP 2 - DEPLOY
##
FROM debian:trixie-slim

RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /binary /binary

EXPOSE ${PORT}

ENTRYPOINT ["/binary"]