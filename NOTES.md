# Word Game Challenge

This is the implementation for the Fleet Word Game challenge focusing on the backend perspective.

It doesn't change anything on the specifications requested in terms of ports, API paths and general dynamics. 
A few undefined aspects like messages on winning and error messages were added.

## How to run the service?

```bash
$ go run cmd/main.go
```

## Create a game

```bash

$ curl -XPOST http://localhost:1337
```

## How to run the tests?

```bash
$ go test
```
