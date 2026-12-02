#!/bin/sh

 

CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o image-stage/01-go-can/files/usr/local/bin/go-can