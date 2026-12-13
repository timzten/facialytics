#! /usr/bin/bash

~/go/bin/oapi-codegen -generate types,gin-server,spec -package generated api/openapi.yaml > internal/generated/server.gen.go